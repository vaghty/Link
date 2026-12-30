package calendar

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

// Expire processes one due specialist in a worker transaction. Booking writers
// call the same code after locking the specialist so a stopped worker cannot
// leave expired capacity unavailable.
func Expire(ctx context.Context, c *core.Call) error {
	var key calendarKey
	err := c.Tx.QueryRow(ctx, `SELECT bid,sid FROM slots WHERE kind='hold' AND expires<=$1 ORDER BY expires,id LIMIT 1`, c.Now()).Scan(&key.bid, &key.sid)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	d, err := loadDiary(ctx, c, key, true)
	if err != nil {
		return err
	}
	return d.expire(ctx, c)
}

func (d diary) expire(ctx context.Context, c *core.Call) error {
	rows, err := c.Tx.Query(ctx, `WITH released AS (
        UPDATE slots SET kind='released',expires=NULL WHERE bid=$1 AND sid=$2 AND kind='hold' AND expires<=$3
        RETURNING id
    ), expired AS (
        UPDATE proposals SET state='expired'
        WHERE bid=$1 AND sid=$2 AND state='open' AND hold IN (SELECT id FROM released)
        RETURNING id,request_id,booking_id
    ), reopened AS (
        UPDATE requests SET state='expired' WHERE state='offered' AND id IN (SELECT request_id FROM expired)
    )
    SELECT e.id,coalesce(r.customer,b.customer) FROM expired e
    LEFT JOIN requests r ON r.id=e.request_id LEFT JOIN bookings b ON b.id=e.booking_id`, d.bid, d.sid, c.Now())
	if err != nil {
		return err
	}
	type expired struct{ ID, Customer int64 }
	expiredRows, err := pgx.CollectRows(rows, pgx.RowToStructByPos[expired])
	if err != nil {
		return err
	}
	for _, p := range expiredRows {
		target := entity("proposal", p.ID)
		if _, err := c.Tx.Exec(ctx, `INSERT INTO audit(target,action,delta,at) VALUES ($1,'proposal.expired','{}',$2)`, target, c.Now()); err != nil {
			return err
		}
		s := scope{d, p.Customer}
		if err := s.emit(ctx, c, "proposal.expired", target, p.ID, s.customer, s.specialist); err != nil {
			return err
		}
	}
	return nil
}
