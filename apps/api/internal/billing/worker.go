package billing

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Worker struct {
	Pool     *pgxpool.Pool
	Now      func() time.Time
	Gateways map[string]PaymentGateway
}

type job struct {
	Attempt
	bid          int64
	state, lease string
	tries        int
}

// The single SQL command commits the claim before the provider call. Changing
// queued to creating fences off a second checkout if the process crashes before
// the provider token can be recorded. That case requires human investigation.
func (w Worker) claim(ctx context.Context) (job, error) {
	var j job
	now := w.Now().UTC()
	err := w.Pool.QueryRow(ctx, `
        WITH candidate AS (
            SELECT a.id, a.state, o.id AS oid, o.bid, o.rial
            FROM attempts a JOIN orders o ON o.id=a.order_id
            WHERE a.next_check <= $1 AND (a.lease_until IS NULL OR a.lease_until <= $1)
            AND o.status IN ('pending','checking')
            ORDER BY a.next_check,a.id FOR UPDATE OF a SKIP LOCKED LIMIT 1
        )
        UPDATE attempts a SET lease_id=gen_random_uuid(),lease_until=$2,
            state=CASE WHEN c.state='queued' THEN 'creating' ELSE c.state END
        FROM candidate c WHERE a.id=c.id
        RETURNING c.oid::text,a.id::text,a.gateway,coalesce(a.provider_id,''),c.rial,c.bid,c.state,a.lease_id::text,a.tries`,
		now, now.Add(30*time.Second)).Scan(&j.OrderID, &j.ID, &j.Gateway, &j.ProviderID, &j.Rial, &j.bid, &j.state, &j.lease, &j.tries)
	return j, err
}

type result struct {
	checkout Checkout
	proof    Settlement
	err      error
}

func (w Worker) process(ctx context.Context, j job) result {
	gateway := w.Gateways[j.Gateway]
	if gateway == nil {
		return result{err: ErrUnavailable}
	}
	if j.state == "queued" {
		checkout, err := gateway.Create(ctx, j.Attempt)
		return result{checkout: checkout, err: err}
	}
	if j.ProviderID == "" {
		return result{err: ErrMismatch}
	}
	var proof Settlement
	var err error
	if j.state == "verify" {
		proof, err = gateway.Verify(ctx, j.Attempt)
	} else {
		proof, err = gateway.Inquiry(ctx, j.Attempt)
	}
	// When the provider gives no timestamp, record the instant the server
	// received its authoritative confirmation, never the browser return time.
	if err == nil && proof.VerifiedAt.IsZero() {
		proof.VerifiedAt = w.Now().UTC()
	}
	return result{proof: proof, err: err}
}

// RunOnce claims at most one due attempt. A failed commit leaves its lease
// recoverable. No HTTP call runs under a database lock.
func (w Worker) RunOnce(ctx context.Context) (bool, error) {
	j, err := w.claim(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	remote, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	out := w.process(remote, j)
	return true, w.persist(ctx, j, out)
}

var delays = [...]time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}

func (w Worker) persist(ctx context.Context, j job, out result) error {
	return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		// All writes touching access lock business -> order -> attempt. The
		// final lease comparison discards delayed work from a dead worker.
		var owner int64
		if err := tx.QueryRow(ctx, "SELECT owner_id FROM businesses WHERE id=$1 FOR UPDATE", j.bid).Scan(&owner); err != nil {
			return err
		}
		var term, status string
		var rial int64
		if err := tx.QueryRow(ctx, "SELECT term,rial,status FROM orders WHERE id=$1 AND bid=$2 FOR UPDATE", j.OrderID, j.bid).Scan(&term, &rial, &status); err != nil {
			return err
		}
		var current Attempt
		err := tx.QueryRow(ctx, `SELECT order_id::text,id::text,gateway,coalesce(provider_id,'') FROM attempts
            WHERE id=$1 AND lease_id=$2 FOR UPDATE`, j.ID, j.lease).Scan(&current.OrderID, &current.ID, &current.Gateway, &current.ProviderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		current.Rial = rial
		now := w.Now().UTC()
		if status == "paid" {
			if out.err == nil && out.proof.Ref != "" {
				var ref string
				if err = tx.QueryRow(ctx, "SELECT ref FROM grants WHERE order_id=$1", j.OrderID).Scan(&ref); err != nil {
					return err
				}
				if ref != out.proof.Ref {
					return recordState(ctx, tx, j, now, "paid", "review", nil, "additional_reference")
				}
			}
			return recordState(ctx, tx, j, now, "paid", "paid", nil, "already_paid")
		}
		if status != "pending" && status != "checking" {
			return nil
		}
		if j.Attempt != current {
			return recordState(ctx, tx, j, now, "review", "review", nil, "attempt_changed")
		}
		if j.state == "queued" || j.state == "creating" {
			return finishCreation(ctx, tx, j, now, out)
		}
		switch {
		case errors.Is(out.err, ErrRejected):
			return recordState(ctx, tx, j, now, "failed", "failed", nil, "rejected")
		case errors.Is(out.err, ErrMismatch):
			return recordState(ctx, tx, j, now, "review", "review", nil, "mismatch")
		case out.err != nil:
			if j.tries >= len(delays) {
				return recordState(ctx, tx, j, now, "review", "review", nil, "exhausted")
			}
			next := now.Add(delays[j.tries])
			j.tries++
			// A checkout still in progress remains usable until a callback
			// or an explicit check. Transport failures hide the payment URL.
			if j.state == "pending" && errors.Is(out.err, ErrPending) {
				return recordState(ctx, tx, j, now, "pending", "pending", &next, "in_progress")
			}
			return recordState(ctx, tx, j, now, "checking", "checking", &next, "uncertain")
		case out.proof.Attempt != current || strings.TrimSpace(out.proof.Ref) == "" || out.proof.VerifiedAt.IsZero() || out.proof.VerifiedAt.After(now):
			return recordState(ctx, tx, j, now, "review", "review", nil, "mismatch")
		default:
			return grant(ctx, tx, j, now, out.proof, term, owner)
		}
	})
}

func finishCreation(ctx context.Context, tx pgx.Tx, j job, now time.Time, out result) error {
	if errors.Is(out.err, ErrRejected) {
		return recordState(ctx, tx, j, now, "failed", "failed", nil, "rejected")
	}
	if out.err != nil || out.checkout.ProviderID == "" {
		// No authority means no safe inquiry and no automatic second Create.
		return recordState(ctx, tx, j, now, "review", "review", nil, "checkout_unknown")
	}
	// A duplicated authority is ambiguous: isolate the new attempt instead
	// of letting it reuse another order's receipt.
	err := pgx.BeginFunc(ctx, tx, func(savepoint pgx.Tx) error {
		_, err := savepoint.Exec(ctx, "UPDATE attempts SET provider_id=$1,redirect=nullif($2,'') WHERE id=$3",
			out.checkout.ProviderID, out.checkout.Redirect, j.ID)
		return err
	})
	var dbErr interface{ SQLState() string }
	if errors.As(err, &dbErr) && dbErr.SQLState() == "23505" {
		return recordState(ctx, tx, j, now, "review", "review", nil, "duplicate_authority")
	}
	if err != nil {
		return err
	}
	// The local adapter has no payment page. It waits for the owner's
	// explicit check. Remote checkouts also get an inquiry if return is lost.
	var next *time.Time
	if out.checkout.Redirect != "" {
		due := now.Add(time.Minute)
		next = &due
	}
	return recordState(ctx, tx, j, now, "pending", "pending", next, "created")
}

func recordState(ctx context.Context, tx pgx.Tx, j job, now time.Time, status, state string, next *time.Time, reason string) error {
	_, err := tx.Exec(ctx, `UPDATE attempts SET lease_id=NULL,lease_until=NULL,updated_at=$2,state=$3,tries=$4,
        next_check=$5, redirect=CASE WHEN $3='pending' THEN redirect END WHERE id=$1`, j.ID, now, state, j.tries, next)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "UPDATE orders SET status=$2 WHERE id=$1", j.OrderID, status); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit(target,action,delta,at) VALUES($1,'payment.reconciled',$2,$3)`,
		"order:"+j.OrderID, map[string]any{"state": state, "reason": reason, "attempt": j.ID, "gateway": j.Gateway}, now)
	return err
}

func grant(ctx context.Context, tx pgx.Tx, j job, now time.Time, proof Settlement, term string, owner int64) error {
	tag, err := tx.Exec(ctx, `INSERT INTO receipts(gateway,ref,attempt,order_id,verified_rial)
        VALUES($1,$2,$3,$4,$5) ON CONFLICT (gateway,ref) DO NOTHING`, j.Gateway, proof.Ref, j.ID, j.OrderID, j.Rial)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return recordState(ctx, tx, j, now, "review", "review", nil, "duplicate_reference")
	}
	var previous *time.Time
	if err = tx.QueryRow(ctx, "SELECT max(ends) FROM grants WHERE bid=$1", j.bid).Scan(&previous); err != nil {
		return err
	}
	start := renewalStart(proof.VerifiedAt, previous)
	end, err := renewalEnd(start, term)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO grants(order_id,bid,gateway,ref,starts,ends) VALUES($1,$2,$3,$4,$5,$6)`,
		j.OrderID, j.bid, j.Gateway, proof.Ref, start, end)
	if err != nil {
		return err
	}
	// Entitlement follows the grant dates. Never modify administrative
	// suspension, publication consent or an existing booking on renewal.
	for _, event := range []struct {
		topic string
		due   time.Time
	}{
		{"subscription.extended", now}, {"subscription.grace", end}, {"subscription.expiring", end.Add(gracePeriod - 24*time.Hour)},
	} {
		_, err = tx.Exec(ctx, `INSERT INTO outbox(id,topic,entity,recipient,payload,due) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5)`,
			event.topic, "order:"+j.OrderID, owner, map[string]any{"bid": j.bid, "end": end, "term": term, "renewal": previous != nil}, event.due)
		if err != nil {
			return err
		}
	}
	return recordState(ctx, tx, j, now, "paid", "paid", nil, "verified")
}
