package main

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"github.com/vaghty/Link/apps/api/internal/billing"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/httpapi"
	"github.com/vaghty/Link/apps/api/internal/media"
	"github.com/vaghty/Link/apps/api/internal/studio"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := core.Pool(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "http://localhost:3000"
	}
	api := httpapi.Server{Pool: pool, Origin: origin, Now: core.Clock(), Handlers: httpapi.Modules()}
	if url := os.Getenv("REDIS_URL"); url != "" {
		opts, err := redis.ParseURL(url)
		if err != nil {
			log.Fatal("invalid REDIS_URL")
		}
		client := redis.NewClient(opts)
		defer client.Close()
		api.Rate = studio.RedisRate(client)
	}
	slog.SetDefault(telemetry.Logger())
	r := api.Router()
	defer telemetry.Mount(r, pool)()
	r.Get("/callbacks/{gateway}", billing.Callback(pool, api.Now))
	media.Mount(r, pool, api.Now)
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err = <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err = server.Shutdown(drain); err != nil {
			log.Print(err)
		}
	}
}
