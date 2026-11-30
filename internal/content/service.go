package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"portal-unt-back/internal/concurrencia"
	"sort"
	"strings"
	"time"

	"portal-unt-back/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSinVersion = errors.New("la versión indicada no existe")

type Doc struct {
	Clave         string          `json:"clave"`
	Datos         json.RawMessage `json:"datos"`
	Version       int             `json:"version"`
	ActualizadoEn time.Time       `json:"actualizadoEn"`
}

type VersionInfo struct {
	Version int       `json:"version"`
	AutorID *int64    `json:"autorId"`
	Fecha   time.Time `json:"fecha"`
}

type Service struct {
	DB  *pgxpool.Pool
	Reg *Registry
	// OnChange se invoca tras cada escritura con el ámbito que cambió (invalida el perfil público de las
	// escuelas que dependen de él).
	OnChange func(tenant.Ambito)
}

func (s *Service) Get(ctx context.Context, a tenant.Ambito, clave string) (*Doc, error) {
	if !s.Reg.Existe(clave) {
		return nil, ErrClaveDesconocida
	}
	d := Doc{Clave: clave}
	err := s.DB.QueryRow(ctx, `SELECT datos, version, actualizado_en FROM contenido
		WHERE ambito_tipo=$1 AND ambito_id=$2 AND clave=$3`, a.Tipo, a.ID, clave).
		Scan(&d.Datos, &d.Version, &d.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tenant.ErrNoEncontrado
	}
	return &d, err
}

// Put valida contra el esquema, guarda y registra una nueva versión en el historial.
// Put valida, guarda y versiona. esperada = versión que el editor tenía cargada (-1 = sin comprobar; 0 = documento nuevo).
func (s *Service) Put(ctx context.Context, a tenant.Ambito, clave string, datos json.RawMessage, autor *int64, esperada int) (*Doc, error) {
	if err := s.Reg.Validar(clave, datos); err != nil {
		return nil, err
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	d := Doc{Clave: clave, Datos: datos}
	err = tx.QueryRow(ctx, `INSERT INTO contenido (ambito_tipo, ambito_id, clave, datos, version, actualizado_por, actualizado_en)
		VALUES ($1,$2,$3,$4,1,$5,now())
		ON CONFLICT (ambito_tipo, ambito_id, clave) DO UPDATE
		SET datos=EXCLUDED.datos, version=contenido.version+1, actualizado_por=EXCLUDED.actualizado_por, actualizado_en=now()
		WHERE $6::int < 0 OR contenido.version=$6
		RETURNING version, actualizado_en`, a.Tipo, a.ID, clave, datos, autor, esperada).Scan(&d.Version, &d.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) { // la versión vigente ya no es la que el editor cargó
		_ = tx.Rollback(ctx)
		actual, e2 := s.Get(ctx, a, clave)
		if e2 != nil {
			return nil, e2
		}
		var por *string
		_ = s.DB.QueryRow(ctx, `SELECT u.nombre FROM contenido c JOIN usuario u ON u.id=c.actualizado_por
			WHERE c.ambito_tipo=$1 AND c.ambito_id=$2 AND c.clave=$3`, a.Tipo, a.ID, clave).Scan(&por)
		c := &concurrencia.Conflicto{Version: actual.Version, Actual: actual}
		if por != nil {
			c.Por = *por
		}
		return nil, c
	}
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO contenido_version (ambito_tipo, ambito_id, clave, version, datos, autor_id)
		VALUES ($1,$2,$3,$4,$5,$6)`, a.Tipo, a.ID, clave, d.Version, datos, autor); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.changed(a)
	return &d, nil
}

// Resumen indica qué secciones tienen contenido propio en un ámbito.
type Resumen struct {
	Clave         string    `json:"clave"`
	Version       int       `json:"version"`
	ActualizadoEn time.Time `json:"actualizadoEn"`
}

func (s *Service) Listar(ctx context.Context, a tenant.Ambito) ([]Resumen, error) {
	rows, err := s.DB.Query(ctx, `SELECT clave, version, actualizado_en FROM contenido WHERE ambito_tipo=$1 AND ambito_id=$2 ORDER BY clave`, a.Tipo, a.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Resumen{}
	for rows.Next() {
		var r Resumen
		if err := rows.Scan(&r.Clave, &r.Version, &r.ActualizadoEn); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Capas devuelve el contenido de una sección en cada nivel de la cadena (nil si ese nivel no tiene).
func (s *Service) Capas(ctx context.Context, cadena []tenant.Ambito, clave string) (map[string]json.RawMessage, error) {
	if !s.Reg.Existe(clave) {
		return nil, ErrClaveDesconocida
	}
	out := map[string]json.RawMessage{}
	for _, a := range cadena {
		out[a.Tipo] = nil
		var datos json.RawMessage
		err := s.DB.QueryRow(ctx, `SELECT datos FROM contenido WHERE ambito_tipo=$1 AND ambito_id=$2 AND clave=$3`, a.Tipo, a.ID, clave).Scan(&datos)
		if err == nil {
			out[a.Tipo] = datos
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	return out, nil
}

func (s *Service) Versiones(ctx context.Context, a tenant.Ambito, clave string) ([]VersionInfo, error) {
	rows, err := s.DB.Query(ctx, `SELECT version, autor_id, creado_en FROM contenido_version
		WHERE ambito_tipo=$1 AND ambito_id=$2 AND clave=$3 ORDER BY version DESC LIMIT 100`, a.Tipo, a.ID, clave)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []VersionInfo{}
	for rows.Next() {
		var v VersionInfo
		if err := rows.Scan(&v.Version, &v.AutorID, &v.Fecha); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Revertir restaura una versión anterior como una versión nueva (el historial no se reescribe).
func (s *Service) Revertir(ctx context.Context, a tenant.Ambito, clave string, version int, autor *int64) (*Doc, error) {
	var datos json.RawMessage
	err := s.DB.QueryRow(ctx, `SELECT datos FROM contenido_version
		WHERE ambito_tipo=$1 AND ambito_id=$2 AND clave=$3 AND version=$4`, a.Tipo, a.ID, clave, version).Scan(&datos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSinVersion
	}
	if err != nil {
		return nil, err
	}
	return s.Put(ctx, a, clave, datos, autor, -1)
}

// Fusionado devuelve, por sección, el contenido de la cadena de ámbitos fusionado:
// lo definido en la escuela gana sobre la facultad y esta sobre la universidad.
func (s *Service) Fusionado(ctx context.Context, cadena []tenant.Ambito) (map[string]any, error) {
	nivel := map[string]int{}
	cond := make([]string, 0, len(cadena))
	args := make([]any, 0, len(cadena)*2)
	for i, a := range cadena {
		nivel[a.Tipo] = i
		cond = append(cond, fmt.Sprintf("(ambito_tipo=$%d AND ambito_id=$%d)", len(args)+1, len(args)+2))
		args = append(args, a.Tipo, a.ID)
	}
	rows, err := s.DB.Query(ctx, `SELECT ambito_tipo, clave, datos FROM contenido WHERE `+strings.Join(cond, " OR "), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type capa struct {
		nivel int
		datos json.RawMessage
	}
	porClave := map[string][]capa{}
	for rows.Next() {
		var tipo, clave string
		var datos json.RawMessage
		if err := rows.Scan(&tipo, &clave, &datos); err != nil {
			return nil, err
		}
		porClave[clave] = append(porClave[clave], capa{nivel[tipo], datos})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for clave, capas := range porClave {
		sort.Slice(capas, func(i, j int) bool { return capas[i].nivel < capas[j].nivel })
		var acumulado any
		for _, c := range capas {
			var v any
			if err := json.Unmarshal(c.datos, &v); err != nil {
				return nil, err
			}
			acumulado = FusionProfunda(acumulado, v)
		}
		out[clave] = acumulado
	}
	return out, nil
}

func (s *Service) changed(a tenant.Ambito) {
	if s.OnChange != nil {
		s.OnChange(a)
	}
}

// FusionProfunda combina dos valores JSON: los objetos se mezclan campo a campo;
// listas y escalares de "sobre" reemplazan a los de "base".
func FusionProfunda(base, sobre any) any {
	mb, okB := base.(map[string]any)
	ms, okS := sobre.(map[string]any)
	if !okB || !okS {
		if sobre == nil {
			return base
		}
		return sobre
	}
	res := make(map[string]any, len(mb)+len(ms))
	for k, v := range mb {
		res[k] = v
	}
	for k, v := range ms {
		res[k] = FusionProfunda(res[k], v)
	}
	return res
}
