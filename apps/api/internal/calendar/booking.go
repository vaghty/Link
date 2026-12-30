package calendar

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type booking struct {
	ID      int64  `json:"booking"`
	Bid     int64  `json:"bid"`
	Sid     int64  `json:"sid"`
	Name    string `json:"businessName"`
	Title   string `json:"title"`
	Rial    int64  `json:"rial"`
	Address string `json:"address,omitempty"`
	period
	State    string `json:"state"`
	Version  int64  `json:"version"`
	Proposal int64  `json:"proposal,omitempty"`
	slotID   int64
	snapshot terms
}

const bookingSQL = `SELECT b.id,b.bid,b.sid,x.name,b.terms,lower(s.span),upper(s.span),b.state,b.version,b.slot,
    coalesce((SELECT p.id FROM proposals p WHERE p.booking_id=b.id AND p.state='open' AND p.deadline>$1),0)
    FROM bookings b JOIN slots s ON s.bid=b.bid AND s.sid=b.sid AND s.id=b.slot
    JOIN businesses x ON x.id=b.bid`

func scanBooking(row pgx.Row) (booking, error) {
	var b booking
	err := row.Scan(&b.ID, &b.Bid, &b.Sid, &b.Name, &b.snapshot, &b.Start, &b.End, &b.State, &b.Version, &b.slotID, &b.Proposal)
	if err != nil {
		return b, resolve(err)
	}
	b.Start, b.End = b.Start.UTC(), b.End.UTC()
	b.Title, b.Rial, b.Address = b.snapshot.Title, b.snapshot.Rial, b.snapshot.Address
	b.snapshot.Minutes = int(b.End.Sub(b.Start) / time.Minute)
	return b, nil
}

func readBooking(ctx context.Context, c *core.Call, id int64, lock bool) (booking, error) {
	sql := bookingSQL + " WHERE b.id=$2"
	if lock {
		sql += " FOR UPDATE OF b"
	}
	return scanBooking(c.Tx.QueryRow(ctx, sql, c.Now(), id))
}

func existingBooking(ctx context.Context, c *core.Call, lock bool) (scope, booking, error) {
	id := c.Num("booking")
	s, err := parties(ctx, c, "booking", id, lock)
	if err != nil {
		return s, booking{}, err
	}
	b, err := readBooking(ctx, c, id, lock)
	return s, b, err
}

func getBooking(ctx context.Context, c *core.Call) (any, error) {
	_, b, err := existingBooking(ctx, c, false)
	return b, err
}

func listBookings(ctx context.Context, c *core.Call) (any, error) {
	sql := bookingSQL + " WHERE b.customer=$2 ORDER BY lower(s.span) DESC,b.id DESC LIMIT 51 OFFSET $3"
	args := []any{c.Now(), c.Actor, c.Offset}
	if c.Op == "get_owner_bid_bookings" {
		day, err := time.ParseInLocation(time.DateOnly, c.Params["day"], tehran)
		if err != nil {
			return nil, core.Invalid()
		}
		sql = bookingSQL + `
            JOIN specialists sp ON sp.bid=b.bid AND sp.id=b.sid
            WHERE sp.actor=$2 AND sp.active AND b.bid=$4 AND lower(s.span)>=$5 AND lower(s.span)<$6
            ORDER BY lower(s.span),b.id LIMIT 51 OFFSET $3`
		args = append(args, c.Num("bid"), day, day.AddDate(0, 0, 1))
	}
	rows, err := c.Tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (booking, error) { return scanBooking(r) })
}

func reserve(ctx context.Context, c *core.Call) (any, error) {
	var input struct {
		Bid, Sid, Service, Version int64
		Start                      time.Time
	}
	if json.Unmarshal(c.Body, &input) != nil {
		return nil, core.Invalid()
	}
	d, err := loadDiary(ctx, c, calendarKey{input.Bid, input.Sid}, true)
	if err != nil {
		return nil, err
	}
	if c.Actor == d.specialist || !d.accepts(c.Now()) {
		return nil, unavailable()
	}
	t, err := d.offering(ctx, c, input.Service, true)
	if err != nil {
		return nil, err
	}
	if t.ServiceVersion != input.Version {
		return nil, core.Stale()
	}
	if err := d.expire(ctx, c); err != nil {
		return nil, err
	}
	if !d.accepts(c.Now()) {
		return nil, unavailable()
	}
	slotID, err := d.occupy(ctx, c, input.Start, t.Minutes, nil)
	if err != nil {
		return nil, err
	}
	s := scope{d, c.Actor}
	return s.confirm(ctx, c, slotID, &input.Service, nil, t)
}

// Confirmation consumes either a new slot or a quote's existing hold. Retain
// the agreed terms even when the provider edits their service or address later.
func (s scope) confirm(ctx context.Context, c *core.Call, slotID int64, service, request *int64, t terms) (booking, error) {
	var id int64
	err := c.Tx.QueryRow(ctx, `INSERT INTO bookings(bid,sid,customer,slot,service,request_id,terms,state)
        VALUES($1,$2,$3,$4,$5,$6,$7,'confirmed') RETURNING id`,
		s.bid, s.sid, s.customer, slotID, service, request, t).Scan(&id)
	if err != nil {
		return booking{}, err
	}
	return s.bookingEvent(ctx, c, id, "confirmed")
}

func (s scope) bookingEvent(ctx context.Context, c *core.Call, id int64, event string) (booking, error) {
	b, err := readBooking(ctx, c, id, false)
	if err != nil {
		return b, err
	}
	target := entity("booking", id)
	history := map[string]any{"event": event, "version": b.Version, "start": b.Start, "end": b.End}
	if err := c.Audit(ctx, target, history); err != nil {
		return b, err
	}
	return b, s.emit(ctx, c, "booking."+event, target, b.Version, s.customer, s.specialist)
}

func changeBooking(ctx context.Context, c *core.Call) (any, error) {
	var input struct {
		Version         int64
		Start           time.Time
		Reason, Outcome string
	}
	if json.Unmarshal(c.Body, &input) != nil {
		return nil, core.Invalid()
	}
	s, b, err := existingBooking(ctx, c, true)
	if err != nil {
		return nil, err
	}
	if input.Version != b.Version {
		return nil, core.Stale()
	}
	if b.State != "confirmed" {
		return nil, conflict()
	}
	if err := s.expire(ctx, c); err != nil {
		return nil, err
	}
	now := c.Now()
	if c.Op == "post_bookings_booking_outcome" {
		if !s.isProvider(c.Actor) {
			return nil, core.Missing()
		}
		if now.Before(b.End) {
			return nil, conflict()
		}
		if input.Outcome != "done" && input.Outcome != "absent" {
			return nil, core.Invalid()
		}
		if _, err := c.Tx.Exec(ctx, `UPDATE bookings SET state=$1,version=version+1 WHERE id=$2`, input.Outcome, b.ID); err != nil {
			return nil, err
		}
		return s.bookingEvent(ctx, c, b.ID, input.Outcome)
	}
	if !now.Before(b.Start) {
		return nil, conflict()
	}
	if c.Op == "post_bookings_booking_moves" {
		if !s.active || b.Proposal != 0 {
			return nil, conflict()
		}
		t := b.snapshot
		t.BookingVersion = b.Version
		return s.offer(ctx, c, 0, b.ID, t, input.Start, b.Start)
	}
	if err := s.closePending(ctx, c, 0, b.ID, "withdrawn"); err != nil {
		return nil, err
	}
	if err := s.transitionSlot(ctx, c, b.slotID, "booked", "released"); err != nil {
		return nil, err
	}
	_, err = c.Tx.Exec(ctx, `UPDATE bookings SET state='cancelled',version=version+1,cancel_reason=nullif($1,'') WHERE id=$2`, strings.TrimSpace(input.Reason), b.ID)
	if err != nil {
		return nil, err
	}
	return s.bookingEvent(ctx, c, b.ID, "cancelled")
}
