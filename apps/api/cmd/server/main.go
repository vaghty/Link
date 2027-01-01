package main

import (
	"context"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/vaghty/Link/apps/api/internal/billing"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/httpapi"
	"github.com/vaghty/Link/apps/api/internal/imaging"
	"github.com/vaghty/Link/apps/api/internal/media"
	"github.com/vaghty/Link/apps/api/internal/maptiles"
	"github.com/vaghty/Link/apps/api/internal/ratelimit"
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
	var redisClient *redis.Client
	if url := os.Getenv("REDIS_URL"); url != "" {
		opts, err := redis.ParseURL(url)
		if err != nil || (cfg.Real && (opts.TLSConfig == nil || opts.TLSConfig.InsecureSkipVerify)) {
			log.Fatal("invalid REDIS_URL")
		}
		redisClient = redis.NewClient(opts)
		defer redisClient.Close()
		api.Rate = identity.RedisRate(redisClient)
		api.Dependencies = func(ctx context.Context) error { return redisClient.Ping(ctx).Err() }
	}
	slog.SetDefault(telemetry.Logger())
	r := api.Router()

	// Initialize admin routes
	InitAdminRoutes(r)

	// Admin authentication middleware applies to all admin routes
	r.Use(AdminAuthMiddleware)

	// Rate limiting (if Redis available) - apply globally
	if redisClient != nil {
		rl := ratelimit.New(redisClient)
		// Apply API rate limiting to all endpoints
		r.Use(ratelimit.API(rl))
		// Admin gets higher limits
		r.Route("/admin", func(adminRouter chi.Router) {
			adminRouter.Use(ratelimit.Admin(rl))
		})
		// Stricter limits for auth endpoints
		r.Route("/v1/auth", func(authRouter chi.Router) {
			authRouter.Use(ratelimit.Auth(rl))
		})
		// Stricter for login/verify
		r.Route("/v1/auth/login", func(loginRouter chi.Router) {
			loginRouter.Use(ratelimit.Strict(rl))
		})
		r.Route("/v1/auth/verify", func(verifyRouter chi.Router) {
			verifyRouter.Use(ratelimit.Strict(rl))
		})
	}

	defer telemetry.Mount(r, pool)()
	r.Get("/callbacks/{gateway}", billing.Callback(pool, api.Now))

	// Map tiles endpoint
	if tiles, err := maptiles.NewTileHandler(); err == nil && tiles != nil {
		r.Get("/tiles/*", tiles.ServeHTTP)
	}

	// Image processing endpoints
	if imgProc, err := imaging.NewImageProcessor(); err == nil && imgProc != nil {
		r.Post("/v1/upload/image", imgProc.ProcessUpload)
		r.Get("/img/*", imgProc.ServeImage)
	}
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
