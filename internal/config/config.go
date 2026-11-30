package config

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port          string
	DatabaseURL   string
	DBSchema      string
	DBMinConns    int32 // conexiones que se mantienen abiertas sin visitas (0 = el servicio puede dormir)
	JWTSecret     string
	UploadDir     string
	CORSOrigins   []string
	AdminEmail    string
	AdminPassword string
	SeedFile      string
	SeedOnStart   bool
	// Carpeta con copias de los archivos subidos que acompañan a la imagen; al arrancar se reponen los que falten.
	UploadsIniciales string
	// Carpeta de las copias en disco del perfil público (PERFIL_CACHE_DIR). Por defecto, «perfiles» junto a
	// UPLOAD_DIR (en Railway: /data/perfiles, dentro del volumen). "off" la desactiva.
	PerfilCacheDir string

	// Seguridad
	CookieSecure   bool          // la cookie de sesión solo viaja por HTTPS (en http://localhost los navegadores lo permiten)
	ConfiarProxy   bool          // TRUST_PROXY=true solo si hay un proxy de confianza delante: entonces se lee X-Forwarded-For
	CabeceraIP     string        // CLIENT_IP_HEADER: cabecera donde el proxy de confianza entrega la IP real (opcional)
	HSTS           bool          // enviar Strict-Transport-Security (solo si el sitio se sirve por HTTPS)
	SesionInactiva time.Duration // la sesión expira tras este tiempo sin uso (se renueva con la actividad)
	SesionMaxima   time.Duration // tope absoluto de una sesión, aunque haya actividad
	OrigenesSitio  []string      // orígenes del sitio público que el panel puede incrustar en la vista previa (CSP frame-src)
}

var identificador = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

func Load() (Config, error) {
	cargarDotEnv(".env")
	c := Config{
		Port:             env("PORT", "8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		DBSchema:         env("DB_SCHEMA", "portal"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		UploadDir:        env("UPLOAD_DIR", "./data/uploads"),
		AdminEmail:       os.Getenv("ADMIN_EMAIL"),
		AdminPassword:    os.Getenv("ADMIN_PASSWORD"),
		SeedFile:         env("SEED_FILE", "./seed/informatica.json"),
		SeedOnStart:      env("SEED_ON_START", "true") == "true",
		UploadsIniciales: env("UPLOADS_SEED_DIR", "./seed/uploads"),
		PerfilCacheDir:   os.Getenv("PERFIL_CACHE_DIR"),
		CookieSecure:     env("COOKIE_SECURE", "true") != "false",
		ConfiarProxy:     env("TRUST_PROXY", "false") == "true",
		HSTS:             env("HSTS", "false") == "true",
		CabeceraIP:       strings.TrimSpace(os.Getenv("CLIENT_IP_HEADER")),
		SesionInactiva:   minutos(env("SESSION_IDLE_MINUTES", "30")),
		SesionMaxima:     minutos(env("SESSION_MAX_MINUTES", "720")),
	}
	for _, o := range strings.Split(env("SITE_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.OrigenesSitio = append(c.OrigenesSitio, o)
		}
	}
	for _, o := range strings.Split(env("CORS_ORIGINS", "http://localhost:5173"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if c.DatabaseURL == "" {
		return c, errors.New("falta DATABASE_URL")
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("JWT_SECRET debe tener al menos 32 caracteres (genera uno con: openssl rand -base64 48)")
	}
	for _, o := range c.CORSOrigins {
		if o == "*" {
			return c, errors.New("CORS_ORIGINS no puede ser «*»: indica los orígenes exactos")
		}
	}
	if !identificador.MatchString(c.DBSchema) {
		return c, fmt.Errorf("DB_SCHEMA inválido: %q", c.DBSchema)
	}
	switch c.PerfilCacheDir {
	case "":
		c.PerfilCacheDir = filepath.Join(filepath.Dir(filepath.Clean(c.UploadDir)), "perfiles")
	case "off":
		c.PerfilCacheDir = ""
	}
	return c, nil
}

func entero32(v string) int32 {
	n, err := strconv.ParseInt(v, 10, 32)
	if err != nil || n < 0 || n > 10 {
		return 0
	}
	return int32(n)
}

func minutos(v string) time.Duration {
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 30 * time.Minute
	}
	return time.Duration(n) * time.Minute
}

func env(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}

// cargarDotEnv lee un .env local (si existe) sin pisar variables ya definidas.
func cargarDotEnv(ruta string) {
	f, err := os.Open(ruta) // #nosec G304 -- siempre ".env" fijado en el código
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		k, v, ok := strings.Cut(linea, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if _, definida := os.LookupEnv(k); !definida {
			if err := os.Setenv(k, strings.Trim(strings.TrimSpace(v), `"'`)); err != nil {
				log.Printf("no se pudo definir %q desde .env", k)
			}
		}
	}
}
