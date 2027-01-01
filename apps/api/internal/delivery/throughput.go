package delivery

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Provisional shared ceilings until the providers' account quotas are confirmed.
// Use the database clock so different replicas share a single one-second window.
func reserveSlot(ctx context.Context, tx pgx.Tx, channel string) (bool, error) {
	ceiling := 10
	if channel == "push" {
		ceiling = 100
	}
	var hits int
	err := tx.QueryRow(ctx, `INSERT INTO limits(bucket,hits,until_at)
 VALUES($1,1,statement_timestamp()+interval '1 second')
 ON CONFLICT(bucket) DO UPDATE SET
 hits=CASE WHEN limits.until_at<=statement_timestamp() THEN 1 ELSE least(limits.hits+1,$2+1) END,
 until_at=CASE WHEN limits.until_at<=statement_timestamp() THEN excluded.until_at ELSE limits.until_at END
 RETURNING hits`, "delivery/"+channel, ceiling).Scan(&hits)
	return hits <= ceiling, err
}

// A local quota rejection must neither consume a provider attempt nor hold locks while waiting.
func deferForQuota(ctx context.Context, tx pgx.Tx, e event, now time.Time) error {
	_, err := tx.Exec(ctx, "UPDATE outbox SET lease_id=NULL,lease_until=NULL,due=greatest(due,$2) WHERE id=$1", e.id, now.Add(time.Second))
	return err
}
