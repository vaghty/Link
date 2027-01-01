// Command worker runs independent settlement, expiry and notification loops.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/billing"
	"github.com/vaghty/Link/apps/api/internal/calendar"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/delivery"
	"github.com/vaghty/Link/apps/api/internal/studio"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
)

func main() {
	slog.SetDefault(telemetry.Logger())
	defer telemetry.Tracing()()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := core.LoadConfig()
	if err != nil {
		slog.Error("invalid deployment configuration", "reason", err)
		os.Exit(1)
	}
	pool, err := core.Pool(ctx, cfg)
	if err != nil {
		slog.Error("worker configuration invalid")
		os.Exit(1)
	}
	defer pool.Close()
	now := core.Clock()
	commerce := billing.Worker{Pool: pool, Now: now}
	notices := delivery.Worker{Pool: pool, Now: now}
	if cfg.Real {
		commerce.Gateways, err = billing.RealGateways(cfg.Origin, os.Getenv("VANDAR_API_KEY"), os.Getenv("ZARINPAL_MERCHANT_ID"))
		if err != nil {
			slog.Error("invalid gateway configuration")
			os.Exit(1)
		}
		identity, err := studio.NewIdentity(cfg.IdentityKey)
		if err != nil {
			slog.Error("invalid identity configuration")
			os.Exit(1)
		}
		notices.OpenOTP = identity.OpenOTP
		notices.OTP, err = delivery.NewKavenegar(os.Getenv("KAVENEGAR_API_KEY"), os.Getenv("KAVENEGAR_SENDER"), os.Getenv("KAVENEGAR_TEMPLATE"))
		if err != nil {
			slog.Error("invalid SMS configuration")
			os.Exit(1)
		}
		credentials, err := os.ReadFile(os.Getenv("FCM_SERVICE_ACCOUNT_FILE"))
		if err != nil {
			slog.Error("FCM credentials unavailable")
			os.Exit(1)
		}
		notices.Provider, err = delivery.NewProviders(pool, notices.OTP, credentials, cfg.IdentityKey)
		if err != nil {
			slog.Error("invalid FCM configuration")
			os.Exit(1)
		}
	} else {
		commerce.Gateways = billing.SyntheticGateways()
		notices.Provider = delivery.Synthetic{}
	}
	expire := func(ctx context.Context) (bool, error) {
		return false, pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			return calendar.Expire(ctx, &core.Call{Tx: tx, Now: now, ID: uuid.NewString, Op: "proposal.expired"})
		})
	}
	var wg sync.WaitGroup
	for name, work := range map[string]func(context.Context) (bool, error){"delivery": notices.RunOnce, "billing": commerce.RunOnce, "expiry": expire} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				attempt, cancel := context.WithTimeout(ctx, 25*time.Second)
				busy, err := work(attempt)
				cancel()
				if err != nil && ctx.Err() == nil {
					slog.Warn("worker attempt failed", "task", name)
				}
				if err == nil && busy {
					continue
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Second):
				}
			}
		}()
	}
	wg.Wait()
}
