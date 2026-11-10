package db

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect abre el pool y fija el esquema propio del portal (search_path por
// conexión: funciona también detrás de PgBouncer/Neon pooler).
// minConns es cuántas conexiones se mantienen abiertas aunque no haya visitas: con 0 el servicio queda
// realmente en reposo (el hosting puede suspenderlo y Neon apagar el cómputo); con 2 o más responde
// algo más rápido tras una pausa, a costa de no dormir nunca.
func Connect(ctx context.Context, url, schema string, minConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL inválida: %w", err)
	}
	ident := pgx.Identifier{schema}.Sanitize()
	cfg.MaxConns = 10
	cfg.MinConns = max(minConns, 0)
	// Una conexión muerta (Neon suspendió el cómputo) debe detectarse en segundos, no en minutos.
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	cfg.ConnConfig.DialFunc = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 15 * time.Second}).DialContext
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.MaxConnIdleTime = 3 * time.Minute // Neon suspende el cómputo a los 5 min sin uso
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, "SET search_path TO "+ident+", public")
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no se pudo conectar a la base: %w", err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+ident); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no se pudo crear el esquema: %w", err)
	}
	return pool, nil
}

// Migrate aplica en orden los .sql embebidos que aún no se hayan ejecutado.
func Migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) ([]string, error) {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY, aplicada_en TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return nil, err
	}
	nombres, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, err
	}
	sort.Strings(nombres)
	var aplicadas []string
	for _, n := range nombres {
		var existe bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, n).Scan(&existe); err != nil {
			return aplicadas, err
		}
		if existe {
			continue
		}
		sqlBytes, err := fs.ReadFile(fsys, n)
		if err != nil {
			return aplicadas, err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return aplicadas, err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return aplicadas, fmt.Errorf("migración %s: %w", n, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, n); err != nil {
			_ = tx.Rollback(ctx)
			return aplicadas, err
		}
		if err := tx.Commit(ctx); err != nil {
			return aplicadas, err
		}
		aplicadas = append(aplicadas, n)
	}
	return aplicadas, nil
}
