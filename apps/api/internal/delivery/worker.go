package delivery

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
)

// Message contains no raw device token, phone number, or private answers.
// Target identifies a destination inside the provider adapter.
type Message struct {
	Event, Channel, Target, Title, Path string
	Recipient                           int64
}

type Outcome string

const (
	Accepted  Outcome = "accepted"
	Delivered Outcome = "delivered"
	Retryable Outcome = "retryable"
	Failed    Outcome = "failed"
	Unknown   Outcome = "unknown"
)

type Provider interface {
	Send(context.Context, Message) Outcome
}

// Synthetic acknowledges receipt by a fake service only. It never simulates
// delivery to a person or forwards data to a third party.
type Synthetic struct{}

func (Synthetic) Send(context.Context, Message) Outcome { return Accepted }

type Worker struct {
	Pool     *pgxpool.Pool
	Now      func() time.Time
	Provider Provider
}

type event struct {
	id, topic, entity, role, lease, parent string
	recipient, version                     int64
}
type destinationKey struct{ Channel, Target string }

func (w Worker) claim(ctx context.Context) (event, error) {
	var e event
	now := w.Now()
	err := w.Pool.QueryRow(ctx, `WITH candidate AS (
        SELECT id FROM outbox WHERE done_at IS NULL AND due<=$1 AND (lease_until IS NULL OR lease_until<=$1)
        ORDER BY due,id FOR UPDATE SKIP LOCKED LIMIT 1
    ) UPDATE outbox o SET lease_until=$2,lease_id=gen_random_uuid()
      FROM candidate c WHERE o.id=c.id
      RETURNING o.id::text,o.topic,o.entity,coalesce(o.recipient,0),coalesce(o.payload->>'role',''),
        coalesce((o.payload->>'version')::bigint,0),o.lease_id::text,coalesce(o.traceparent,'')`, now, now.Add(30*time.Second)).
		Scan(&e.id, &e.topic, &e.entity, &e.recipient, &e.role, &e.version, &e.lease, &e.parent)
	return e, err
}

func (e event) active(ctx context.Context, tx pgx.Tx, now time.Time) error {
	var row int
	return tx.QueryRow(ctx, `SELECT 1 FROM outbox WHERE id=$1 AND lease_id=$2 AND lease_until>$3 AND done_at IS NULL FOR UPDATE`,
		e.id, e.lease, now).Scan(&row)
}

func (w Worker) prepare(ctx context.Context, e event) ([]destinationKey, error) {
	var dests []destinationKey
	err := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		now := w.Now()
		if err := e.active(ctx, tx, now); err != nil {
			return err
		}
		// A worker died between dispatch and its acknowledgement. Without
		// an authoritative receipt, retrying might notify the same user twice.
		if _, err := tx.Exec(ctx, `UPDATE deliveries SET state='unknown' WHERE event=$1 AND state='sending'`, e.id); err != nil {
			return err
		}
		allowed, err := e.eligible(ctx, tx, now)
		if err != nil || !allowed {
			return err
		}
		// Freeze the destination set once. A device linked later must not
		// receive old pushes when another channel is being retried.
		tag, err := tx.Exec(ctx, `INSERT INTO deliveries(event,recipient,channel,target,state,tries)
            VALUES ($1,$2,'inbox','account','delivered',1) ON CONFLICT DO NOTHING`, e.id, e.recipient)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			_, err = tx.Exec(ctx, `INSERT INTO deliveries(event,recipient,channel,target,state)
                SELECT $1,$2,'push',d.id::text,'queued' FROM devices d JOIN sessions s ON s.id=d.session_id
                WHERE s.actor=$2 AND s.revoked_at IS NULL AND s.expires>$3 AND d.disabled_at IS NULL
                ON CONFLICT DO NOTHING`, e.id, e.recipient, now)
			if err != nil {
				return err
			}
			if sendSMS(e.topic) {
				_, err = tx.Exec(ctx, `INSERT INTO deliveries(event,recipient,channel,target,state) VALUES($1,$2,'sms','account','queued') ON CONFLICT DO NOTHING`, e.id, e.recipient)
				if err != nil {
					return err
				}
			}
		}
		rows, err := tx.Query(ctx, `SELECT channel,target FROM deliveries WHERE event=$1 AND recipient=$2 AND state IN ('queued','retryable') ORDER BY channel,target`, e.id, e.recipient)
		if err != nil {
			return err
		}
		dests, err = pgx.CollectRows(rows, pgx.RowToStructByPos[destinationKey])
		return err
	})
	return dests, err
}

func sendSMS(topic string) bool {
	switch topic {
	case "booking.confirmed", "booking.moved", "booking.cancelled", "booking.reminder",
		"request.submitted", "request.declined", "request.withdrawn",
		"proposal.opened", "proposal.withdrawn", "proposal.rejected":
		return true
	}
	return false
}

func (w Worker) dispatch(ctx context.Context, e event, d destinationKey) error {
	send := false
	err := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		now := w.Now()
		if err := e.active(ctx, tx, now); err != nil {
			return err
		}
		allowed, err := e.eligible(ctx, tx, now)
		if err != nil {
			return err
		}
		if allowed && d.Channel == "push" {
			err = tx.QueryRow(ctx, `SELECT EXISTS(
                SELECT 1 FROM devices d JOIN sessions s ON s.id=d.session_id
                WHERE d.id=$1 AND s.actor=$2 AND s.revoked_at IS NULL AND s.expires>$3 AND d.disabled_at IS NULL
            )`, d.Target, e.recipient, now).Scan(&allowed)
			if err != nil {
				return err
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE deliveries
            SET state=CASE WHEN $5 THEN 'sending' ELSE 'skipped' END,tries=tries+CASE WHEN $5 THEN 1 ELSE 0 END
            WHERE event=$1 AND recipient=$2 AND channel=$3 AND target=$4 AND state IN ('queued','retryable')`,
			e.id, e.recipient, d.Channel, d.Target, allowed)
		send = allowed && tag.RowsAffected() == 1
		return err
	})
	if err != nil || !send {
		return err
	}
	// The network runs outside both locks and the inbox transaction.
	remote, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	outcome := w.Provider.Send(remote, Message{Event: e.id, Recipient: e.recipient, Channel: d.Channel, Target: d.Target, Title: titles[e.topic], Path: destination(e.entity, e.role)})
	switch outcome {
	case Accepted, Delivered, Failed, Retryable:
	default:
		outcome = Unknown
	}
	_, err = w.Pool.Exec(ctx, `UPDATE deliveries d
        SET state=CASE WHEN $5='retryable' AND tries>=3 THEN 'failed' ELSE $5 END
        WHERE d.event=$1 AND d.recipient=$2 AND d.channel=$3 AND d.target=$4 AND d.state='sending'
        AND EXISTS (SELECT 1 FROM outbox WHERE id=$1 AND lease_id=$6)`,
		e.id, e.recipient, d.Channel, d.Target, string(outcome), e.lease)
	return err
}

// RunOnce writes inbox and external outcomes separately so a provider failure
// cannot undo a committed booking or hide its notification.
func (w Worker) RunOnce(ctx context.Context) (bool, error) {
	e, err := w.claim(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	ctx, finish := telemetry.Consume(ctx, "outbox.dispatch", e.parent)
	defer finish()
	dests, err := w.prepare(ctx, e)
	if err != nil {
		return true, err
	}
	for _, dest := range dests {
		if err := w.dispatch(ctx, e, dest); err != nil {
			return true, err
		}
	}
	now := w.Now()
	_, err = w.Pool.Exec(ctx, `WITH pending AS (
        SELECT max(tries) AS retries FROM deliveries WHERE event=$1 AND state='retryable' AND $5
    ) UPDATE outbox SET lease_id=NULL,
        lease_until=CASE WHEN pending.retries=1 THEN $3::timestamptz WHEN pending.retries>1 THEN $4::timestamptz END,
        done_at=CASE WHEN pending.retries IS NULL THEN $2::timestamptz END
        FROM pending WHERE id=$1 AND lease_id=$6`, e.id, now, now.Add(time.Minute), now.Add(5*time.Minute), len(dests) > 0, e.lease)
	return true, err
}
