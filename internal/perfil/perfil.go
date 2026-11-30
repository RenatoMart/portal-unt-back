package perfil

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/noticias"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/tenant"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

// Paquete es el perfil público ya serializado, listo para servir con ETag.
type Paquete struct {
	Cuerpo []byte
	Gzip   []byte // el mismo cuerpo ya comprimido: se comprime una vez al armarlo, no en cada visita
	ETag   string
}

// Builder arma el perfil completo de una escuela: contenido fusionado
// (universidad → facultad → escuela) más docentes, noticias y malla.
//
// Caché en tres capas:
//   - memoria: cada perfil armado se recuerda hasta que cambia algo que lo afecta;
//   - disco (Dir): copia de cada perfil, para responder al instante tras un reinicio o al despertar,
//     sin esperar a la base de datos; esa copia se sirve y se rearma por detrás;
//   - invalidación por ámbito: un cambio en una escuela solo borra esa escuela; en una facultad, sus
//     escuelas; en la universidad, todas (porque todas heredan su contenido).
type Builder struct {
	Tenant   *tenant.Store
	Content  *content.Service
	Docentes *docentes.Store
	Noticias *noticias.Store
	Plan     *plan.Store
	Dir      string // carpeta de las copias en disco; vacío = sin copia en disco

	mu    sync.RWMutex
	cache map[string]*entrada
	gen   uint64 // sube con cada invalidación: impide guardar un paquete armado con datos viejos
	sf    singleflight.Group
}

// entrada es un perfil recordado y la escuela a la que pertenece (para invalidar por ámbito).
type entrada struct {
	p             *Paquete
	uni, fac, esc int64
	vieja         bool      // copia leída del disco: se sirve, pero hay que rearmarla
	intento       time.Time // último rearmado por detrás (para no reintentar en cada visita si la base no responde)
}

// esperaReintento es lo mínimo entre dos rearmados por detrás de una copia vieja.
const esperaReintento = 30 * time.Second

// Invalidar descarta todos los perfiles (cambios de jerarquía: crear o renombrar escuelas y facultades).
func (b *Builder) Invalidar() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for slug := range b.cache {
		b.borrarCopia(slug)
	}
	b.cache = nil
	b.gen++
}

// InvalidarAmbito descarta solo los perfiles que dependen del ámbito que cambió.
func (b *Builder) InvalidarAmbito(a tenant.Ambito) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.gen++
	for slug, e := range b.cache {
		if afecta(a, e) {
			delete(b.cache, slug)
			b.borrarCopia(slug)
		}
	}
}

func afecta(a tenant.Ambito, e *entrada) bool {
	switch a.Tipo {
	case tenant.Universidad:
		return e.uni == a.ID
	case tenant.Facultad:
		return e.fac == a.ID
	case tenant.Escuela:
		return e.esc == a.ID
	}
	return true // ámbito desconocido: por seguridad, se invalida
}

// Obtener devuelve el perfil de la escuela: de memoria, de la copia en disco (y lo rearma por detrás)
// o, si no hay ninguna, armándolo en el momento.
func (b *Builder) Obtener(ctx context.Context, slug string) (*Paquete, error) {
	b.mu.RLock()
	e := b.cache[slug]
	b.mu.RUnlock()
	if e != nil {
		if e.vieja {
			b.refrescarEnFondo(slug)
		}
		return e.p, nil
	}
	v, err, _ := b.sf.Do(slug, b.trabajo(ctx, slug))
	if err != nil {
		return nil, err
	}
	return v.(*Paquete), nil
}

// Precalentar arma los perfiles de varias escuelas, hasta `paralelo` a la vez (sin saturar la base de datos).
// Las que ya están en memoria y al día se saltan; las copias viejas del disco se rearman.
func (b *Builder) Precalentar(ctx context.Context, slugs []string, paralelo int) {
	b.precalentar(ctx, slugs, paralelo, b.trabajo)
}

func (b *Builder) precalentar(ctx context.Context, slugs []string, paralelo int, armar func(context.Context, string) func() (any, error)) {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(max(1, paralelo))
	for _, slug := range slugs {
		b.mu.RLock()
		e := b.cache[slug]
		b.mu.RUnlock()
		if e != nil && !e.vieja {
			continue
		}
		g.Go(func() error {
			if _, err, _ := b.sf.Do(slug, armar(gctx, slug)); err != nil {
				log.Printf("precalentar %s: %v", slug, err)
			}
			return nil // un fallo no detiene a las demás escuelas
		})
	}
	_ = g.Wait()
}

// refrescarEnFondo rearma una copia vieja sin hacer esperar a quien la pidió.
func (b *Builder) refrescarEnFondo(slug string) {
	b.mu.Lock()
	e := b.cache[slug]
	if e == nil || !e.vieja || time.Since(e.intento) < esperaReintento {
		b.mu.Unlock()
		return
	}
	e.intento = time.Now()
	b.mu.Unlock()
	b.sf.DoChan(slug, b.trabajo(context.Background(), slug)) // el canal tiene espacio: no hace falta leerlo
}

// trabajo arma el perfil y lo guarda en memoria y en disco. Una sola construcción a la vez por escuela
// (singleflight), y que no dependa de que el navegador que la pidió siga esperando.
func (b *Builder) trabajo(ctx context.Context, slug string) func() (any, error) {
	return func() (any, error) {
		b.mu.RLock()
		g := b.gen
		b.mu.RUnlock()
		cctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
		defer cancelar()
		p, esc, err := b.construir(cctx, slug)
		if err != nil {
			return nil, err
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.gen == g { // si hubo un cambio mientras se armaba, este paquete ya está viejo: no se guarda
			if b.cache == nil {
				b.cache = map[string]*entrada{}
			}
			b.cache[slug] = &entrada{p: p, uni: esc.UniversidadID, fac: esc.FacultadID, esc: esc.ID}
			b.guardarCopia(slug, p)
		}
		return p, nil
	}
}

// ---- Copias en disco ----

// slugSeguro limita los nombres de archivo a lo que puede ser un slug (sin rutas ni puntos).
var slugSeguro = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)

const extCopia = ".perfil.gz"

func (b *Builder) rutaCopia(slug string) string {
	if b.Dir == "" || !slugSeguro.MatchString(slug) {
		return ""
	}
	return filepath.Join(b.Dir, slug+extCopia)
}

// guardarCopia escribe el perfil comprimido en disco (atómico: archivo temporal + renombrar).
// Es una ayuda, no un requisito: si falla, solo se registra. Se llama con b.mu tomado.
func (b *Builder) guardarCopia(slug string, p *Paquete) {
	ruta := b.rutaCopia(slug)
	if ruta == "" {
		return
	}
	if err := os.MkdirAll(b.Dir, 0o750); err != nil {
		log.Printf("perfil: no se pudo crear %s: %v", b.Dir, err)
		return
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, p.Gzip, 0o600); err != nil {
		log.Printf("perfil: no se pudo guardar la copia de %s: %v", slug, err)
		return
	}
	if err := os.Rename(tmp, ruta); err != nil {
		_ = os.Remove(tmp)
		log.Printf("perfil: no se pudo guardar la copia de %s: %v", slug, err)
	}
}

// borrarCopia elimina la copia en disco de una escuela. Se llama con b.mu tomado.
func (b *Builder) borrarCopia(slug string) {
	if ruta := b.rutaCopia(slug); ruta != "" {
		if err := os.Remove(ruta); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("perfil: no se pudo borrar la copia de %s: %v", slug, err)
		}
	}
}

// CargarCopias lee las copias en disco al arrancar y las deja en memoria como «viejas»: se sirven al
// instante y se rearman con la primera visita (o con el precalentamiento). Devuelve cuántas cargó.
// Las copias dañadas se borran.
func (b *Builder) CargarCopias() (int, error) {
	if b.Dir == "" {
		return 0, nil
	}
	archivos, err := os.ReadDir(b.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, f := range archivos {
		slug, ok := strings.CutSuffix(f.Name(), extCopia)
		if !ok || !f.Type().IsRegular() || !slugSeguro.MatchString(slug) {
			continue
		}
		e, err := leerCopia(filepath.Join(b.Dir, f.Name()))
		if err != nil {
			log.Printf("perfil: copia dañada de %s, se descarta: %v", slug, err)
			b.borrarCopia(slug)
			continue
		}
		if b.cache == nil {
			b.cache = map[string]*entrada{}
		}
		b.cache[slug] = e
		n++
	}
	return n, nil
}

// maxCopia es el tamaño máximo aceptado al descomprimir una copia (protege la memoria ante un archivo dañado).
const maxCopia = 32 << 20

func leerCopia(ruta string) (*entrada, error) {
	gz, err := os.ReadFile(ruta) // #nosec G304 -- ruta armada con un slug validado dentro de b.Dir
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	cuerpo, err := io.ReadAll(io.LimitReader(zr, maxCopia+1))
	if err != nil {
		return nil, err
	}
	if len(cuerpo) > maxCopia {
		return nil, errors.New("copia demasiado grande")
	}
	var cabecera struct {
		Escuela tenant.EscuelaInfo `json:"escuela"`
	}
	if err := json.Unmarshal(cuerpo, &cabecera); err != nil || cabecera.Escuela.ID == 0 {
		return nil, errors.New("copia sin datos de la escuela")
	}
	esc := cabecera.Escuela
	return &entrada{p: &Paquete{Cuerpo: cuerpo, Gzip: gz, ETag: etag(cuerpo)}, uni: esc.UniversidadID, fac: esc.FacultadID, esc: esc.ID, vieja: true}, nil
}

func etag(cuerpo []byte) string {
	h := sha256.Sum256(cuerpo)
	return `"` + hex.EncodeToString(h[:8]) + `"`
}

func (b *Builder) construir(ctx context.Context, slug string) (*Paquete, *tenant.EscuelaInfo, error) {
	esc, err := b.Tenant.EscuelaBySlug(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	cadena := []tenant.Ambito{{Tipo: tenant.Universidad, ID: esc.UniversidadID}, {Tipo: tenant.Facultad, ID: esc.FacultadID}, {Tipo: tenant.Escuela, ID: esc.ID}}

	var (
		out   map[string]any
		docs  []docentes.Docente
		ns    []noticias.Noticia
		malla map[string]any
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (e error) { out, e = b.Content.Fusionado(gctx, cadena); return })
	g.Go(func() (e error) { docs, e = b.Docentes.List(gctx, esc.ID, true); return })
	g.Go(func() (e error) { ns, _, e = b.Noticias.List(gctx, esc.ID, true, 12, 0); return })
	g.Go(func() (e error) { malla, e = b.Plan.Malla(gctx, esc.ID); return })
	if err := g.Wait(); err != nil {
		return nil, nil, err
	}

	out["escuela"] = esc
	out["docentes"] = docentes.Publico(docs)
	pub := make([]map[string]any, 0, len(ns))
	for _, n := range ns {
		pub = append(pub, n.Publico())
	}
	out["noticias"] = pub
	out["malla"] = malla
	cuerpo, err := json.Marshal(out)
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if _, err := zw.Write(cuerpo); err != nil {
		return nil, nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return &Paquete{Cuerpo: cuerpo, Gzip: buf.Bytes(), ETag: etag(cuerpo)}, esc, nil
}
