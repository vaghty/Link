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
	"github.com/vaghty/Link/apps/api/internal/telemetry"
)

func main() {
	slog.SetDefault(telemetry.Logger())
	defer telemetry.Tracing()()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := core.Pool(ctx)
	if err != nil {
		slog.Error("worker configuration invalid")
		os.Exit(1)
	}
	defer pool.Close()
	now := core.Clock()
	commerce := billing.Worker{Pool: pool, Now: now, Gateways: billing.SyntheticGateways()}
	notices := delivery.Worker{Pool: pool, Now: now, Provider: delivery.Synthetic{}}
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
