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
	"maps"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg, err := core.LoadConfig()
	if err != nil {
		slog.Error("invalid deployment configuration", "reason", err)
		os.Exit(1)
	}
	pool, err := core.Pool(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	api := httpapi.Server{Pool: pool, Origin: cfg.Origin, AdminOrigin: cfg.AdminOrigin, Now: core.Clock(), Handlers: httpapi.Modules()}
	if cidr := os.Getenv("TRUSTED_PROXY_CIDR"); cidr != "" {
		api.TrustedProxy, err = netip.ParsePrefix(cidr)
		if err != nil || api.TrustedProxy.Bits() == 0 {
			log.Fatal("invalid trusted proxy network")
		}
	}
	var identity *studio.Identity
	if cfg.Real {
		identity, err = studio.NewIdentity(cfg.IdentityKey)
		if err != nil || os.Getenv("REDIS_URL") == "" || os.Getenv("MINIO_TLS") != "true" || os.Getenv("MINIO_ENDPOINT") == "" {
			log.Fatal("missing identity, Redis or media configuration")
		}
		maps.Copy(api.Handlers, identity.Handlers())
	}
	if url := os.Getenv("REDIS_URL"); url != "" {
		opts, err := redis.ParseURL(url)
		if err != nil || (cfg.Real && (opts.TLSConfig == nil || opts.TLSConfig.InsecureSkipVerify)) {
			log.Fatal("invalid REDIS_URL")
		}
		client := redis.NewClient(opts)
		defer client.Close()
		api.Rate = identity.RedisRate(client)
		api.Dependencies = func(ctx context.Context) error { return client.Ping(ctx).Err() }
	}
	slog.SetDefault(telemetry.Logger())
	r := api.Router()
	defer telemetry.Mount(r, pool)()
	r.Get("/callbacks/{gateway}", billing.Callback(pool, api.Now))
	if cfg.Real {
		probe, cancel := context.WithTimeout(ctx, 10*time.Second)
		if media.Ready(probe) != nil || api.Dependencies(probe) != nil {
			cancel()
			log.Fatal("media or Redis unavailable")
		}
		cancel()
	}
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
