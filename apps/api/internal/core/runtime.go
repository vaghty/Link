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

func Pool(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" || os.Getenv("LINK_MODE") != "synthetic" {
		return nil, errors.New("synthetic mode and DATABASE_URL required")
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
	return pgxpool.NewWithConfig(ctx, cfg)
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
