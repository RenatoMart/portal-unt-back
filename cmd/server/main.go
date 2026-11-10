package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"portal-unt-back/internal/auth"
	"portal-unt-back/internal/config"
	"portal-unt-back/internal/contacto"
	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/httpapi"
	"portal-unt-back/internal/media"
	"portal-unt-back/internal/noticias"
	"portal-unt-back/internal/perfil"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/platform/db"
	"portal-unt-back/internal/platform/httpx"
	"portal-unt-back/internal/seed"
	"portal-unt-back/internal/tenant"
	"portal-unt-back/migrations"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	if err := run(); err != nil {
		log.Fatalf("error fatal: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DBSchema)
	if err != nil {
		return err
	}
	defer pool.Close()
	aplicadas, err := db.Migrate(ctx, pool, migrations.FS)
	if err != nil {
		return err
	}
	if len(aplicadas) > 0 {
		log.Printf("migraciones aplicadas: %v", aplicadas)
	}

	// server usuario <correo> <nombre> <clave> <rol> <ambito> <slug>: crea una cuenta ligada a un ámbito.
	if len(os.Args) > 1 && os.Args[1] == "usuario" {
		if len(os.Args) != 8 {
			return fmt.Errorf("uso: server usuario <correo> <nombre> <clave> <superadmin|admin|editor> <escuela|facultad|universidad> <slug>")
		}
		a := os.Args[2:]
		if err := (&auth.Store{DB: pool}).CrearUsuario(ctx, a[0], a[1], a[2], a[3], a[4], a[5]); err != nil {
			return err
		}
		log.Printf("cuenta %q lista: %q en %q %q" /* #nosec G706 -- %q escapa saltos de línea y comillas */, a[0], a[3], a[4], a[5])
		return nil
	}

	reg, err := content.NewRegistry()
	if err != nil {
		return err
	}
	tenantStore := &tenant.Store{DB: pool}
	contentSvc := &content.Service{DB: pool, Reg: reg}
	docStore := &docentes.Store{DB: pool}
	notStore := &noticias.Store{DB: pool}
	planStore := &plan.Store{DB: pool}
	mediaStore := &media.Store{DB: pool, Dir: cfg.UploadDir}
	builder := &perfil.Builder{Tenant: tenantStore, Content: contentSvc, Docentes: docStore, Noticias: notStore, Plan: planStore}
	contentSvc.OnChange = builder.Invalidar
	authStore := &auth.Store{DB: pool}

	if cfg.SeedOnStart {
		if _, err := os.Stat(cfg.SeedFile); err == nil {
			err := seed.Run(ctx, seed.Deps{DB: pool, Content: contentSvc, Media: mediaStore, Docentes: docStore, Plan: planStore}, cfg.SeedFile)
			if err != nil {
				return err
			}
		}
	}
	if creado, err := authStore.AsegurarSuperadmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return err
	} else if creado {
		log.Printf("usuario administrador creado: %s", cfg.AdminEmail)
	}

	go func() { // precalienta la caché para que la primera visita sea inmediata
		rows, err := pool.Query(ctx, `SELECT slug FROM escuela WHERE activa`)
		if err != nil {
			return
		}
		var slugs []string
		for rows.Next() {
			var s string
			if rows.Scan(&s) == nil {
				slugs = append(slugs, s)
			}
		}
		rows.Close()
		for _, s := range slugs {
			if _, err := builder.Obtener(ctx, s); err != nil {
				log.Printf("precalentar %s: %v", s, err)
			}
		}
	}()

	api := httpapi.New(httpapi.API{
		Cfg: cfg, DB: pool, Tenant: tenantStore, Content: contentSvc, Perfil: builder, Docentes: docStore,
		Noticias: notStore, Plan: planStore, Media: mediaStore, Contacto: &contacto.Store{DB: pool},
		Auth: authStore, Tokens: auth.Tokens{Secreto: []byte(cfg.JWTSecret), Inactividad: cfg.SesionInactiva, Maxima: cfg.SesionMaxima},
	})
	httpx.ConfiarProxy = cfg.ConfiarProxy
	// Servidor endurecido: todos los plazos explícitos (Slowloris, clientes lentos) y tope de cabeceras.
	srv := &http.Server{
		Addr: ":" + cfg.Port, Handler: api.Routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second,
		MaxHeaderBytes: 32 << 10,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("API escuchando en :%s", cfg.Port)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Println("apagando…")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
	return nil
}
