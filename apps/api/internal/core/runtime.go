package core

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
	"os"
	"strconv"
	"time"
	_ "time/tzdata"
)

func Pool(ctx context.Context, deployment Config) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL required")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "link,public"
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	cfg.ConnConfig.Tracer = telemetry.SQLTracer{}
	cfg.MaxConns = 10
	if raw := os.Getenv("MAX_CONNS"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 1 {
			return nil, errors.New("invalid connection limit")
		}
		cfg.MaxConns = int32(n)
	}
	if deployment.Real && (cfg.ConnConfig.TLSConfig == nil || cfg.ConnConfig.TLSConfig.InsecureSkipVerify || len(cfg.ConnConfig.Fallbacks) > 0) {
		return nil, errors.New("verified database TLS required")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	// The API and worker must agree on the database's deployment environment.
	// Only an operator can bind a fresh database to staging or production.
	check, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	environment := "synthetic"
	if deployment.Real {
		environment = os.Getenv("LINK_ENV")
	}
	var bound bool
	if err = pool.QueryRow(check, `select exists(select 1 from deployment_guard where environment=$1)
 and ($1='synthetic' or not exists(select 1 from accounts where mobile like 'test:%'))`, environment).Scan(&bound); err != nil || !bound {
		pool.Close()
		return nil, errors.New("database unavailable or deployment mismatch")
	}
	return pool, nil
}
func Clock() func() time.Time {
	if raw := os.Getenv("LINK_NOW"); raw != "" {
		t, e := time.Parse(time.RFC3339, raw)
		if e != nil {
			panic("invalid LINK_NOW")
		}
		return func() time.Time { return t.UTC() }
	}
	return func() time.Time { return time.Now().UTC() }
}
