package calendar

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type proposal struct {
	ID      int64  `json:"proposal"`
	Bid     int64  `json:"bid"`
	Sid     int64  `json:"sid"`
	Request int64  `json:"request,omitempty"`
	Booking int64  `json:"booking,omitempty"`
	Title   string `json:"title"`
	Rial    int64  `json:"rial"`
	period
	Deadline time.Time `json:"deadline"`
	State    string    `json:"state"`
	Mine     bool      `json:"mine"`
	snapshot terms
	hold     int64
}

func readProposal(ctx context.Context, c *core.Call, id int64, lock bool) (proposal, error) {
	sql := `SELECT p.id,p.bid,p.sid,coalesce(p.request_id,0),coalesce(p.booking_id,0),p.terms,
        lower(s.span),upper(s.span),p.deadline,p.state,p.author=$2,p.hold
        FROM proposals p JOIN slots s ON s.bid=p.bid AND s.sid=p.sid AND s.id=p.hold WHERE p.id=$1`
	if lock {
		sql += " FOR UPDATE OF p"
	}
	var p proposal
	err := c.Tx.QueryRow(ctx, sql, id, c.Actor).Scan(&p.ID, &p.Bid, &p.Sid, &p.Request, &p.Booking, &p.snapshot, &p.Start, &p.End, &p.Deadline, &p.State, &p.Mine, &p.hold)
	if err != nil {
		return p, resolve(err)
	}
	p.Start, p.End, p.Deadline = p.Start.UTC(), p.End.UTC(), p.Deadline.UTC()
	p.Rial, p.Title = p.snapshot.Rial, p.snapshot.Title
	// The reference fixture predates mandatory quote titles.
	if p.Title == "" {
		p.Title = "درخواست اختصاصی"
		p.snapshot.Title = p.Title
	}
	if p.State == "open" && !p.Deadline.After(c.Now()) {
		p.State = "expired"
	}
	return p, nil
}

func getProposal(ctx context.Context, c *core.Call) (any, error) {
	id := c.Num("proposal")
	if _, err := parties(ctx, c, "proposal", id, false); err != nil {
		return nil, err
	}
	return readProposal(ctx, c, id, false)
}

func (s scope) offer(ctx context.Context, c *core.Call, request, booking int64, t terms, start, cutoff time.Time) (proposal, error) {
	until := deadline(c.Now(), start, cutoff)
	hold, err := s.occupy(ctx, c, start, t.Minutes, &until)
	if err != nil {
		return proposal{}, err
	}
	var id int64
	err = c.Tx.QueryRow(ctx, `INSERT INTO proposals(bid,sid,author,request_id,booking_id,hold,terms,deadline,state)
        VALUES($1,$2,$3,nullif($4::bigint,0),nullif($5::bigint,0),$6,$7,$8,'open') RETURNING id`,
		s.bid, s.sid, c.Actor, request, booking, hold, t, until).Scan(&id)
	if err != nil {
		return proposal{}, err
	}
	if request != 0 {
		if _, err := c.Tx.Exec(ctx, `UPDATE requests SET state='offered' WHERE id=$1`, request); err != nil {
			return proposal{}, err
		}
	}
	if err := s.proposalEvent(ctx, c, id, "opened"); err != nil {
		return proposal{}, err
	}
	return readProposal(ctx, c, id, false)
}

func (s scope) proposalEvent(ctx context.Context, c *core.Call, id int64, event string) error {
	target := entity("proposal", id)
	if err := c.Audit(ctx, target, map[string]string{"event": event}); err != nil {
		return err
	}
	return s.emit(ctx, c, "proposal."+event, target, id, s.other(c.Actor))
}

func (s scope) closePending(ctx context.Context, c *core.Call, request, booking int64, state string) error {
	var id, hold int64
	err := c.Tx.QueryRow(ctx, `UPDATE proposals SET state=$1 WHERE bid=$2 AND sid=$3 AND state='open'
        AND (request_id=$4 OR booking_id=$5) RETURNING id,hold`, state, s.bid, s.sid, request, booking).Scan(&id, &hold)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.transitionSlot(ctx, c, hold, "hold", "released"); err != nil {
		return err
	}
	return c.Audit(ctx, entity("proposal", id), map[string]string{"event": state})
}

func decide(ctx context.Context, c *core.Call) (any, error) {
	var input struct{ Action string }
	if json.Unmarshal(c.Body, &input) != nil {
		return nil, core.Invalid()
	}
	id := c.Num("proposal")
	s, err := parties(ctx, c, "proposal", id, true)
	if err != nil {
		return nil, err
	}
	p, err := readProposal(ctx, c, id, true)
	if err != nil {
		return nil, err
	}
	if !allowedDecision(input.Action, p.Mine) {
		return nil, core.Fail(403, "FORBIDDEN", "اجازهٔ این کار را نداری.")
	}
	if p.State == "expired" || (p.State == "open" && !c.Now().Before(p.Deadline)) {
		return nil, core.Fail(409, "QUOTE_EXPIRED", "مهلت این پیشنهاد تمام شده است.")
	}
	if p.State != "open" {
		return nil, conflict()
	}
	if input.Action == "accept" {
		b, err := s.accept(ctx, c, p)
		if err != nil {
			return nil, err
		}
		return map[string]any{"state": "accepted", "booking": b}, nil
	}
	state, requestState := "rejected", "declined"
	if p.Mine {
		state, requestState = "withdrawn", "pending"
	}
	if err := s.closePending(ctx, c, p.Request, p.Booking, state); err != nil {
		return nil, err
	}
	if p.Request != 0 {
		if _, err := c.Tx.Exec(ctx, `UPDATE requests SET state=$1 WHERE id=$2`, requestState, p.Request); err != nil {
			return nil, err
		}
	}
	err = s.emit(ctx, c, "proposal."+state, entity("proposal", id), id, s.other(c.Actor))
	return map[string]string{"state": state}, err
}

func (s scope) accept(ctx context.Context, c *core.Call, p proposal) (booking, error) {
	if !s.active {
		return booking{}, conflict()
	}
	if p.Request != 0 && !s.accepts(c.Now()) {
		return booking{}, unavailable()
	}
	hours, err := s.workingHours(ctx, c, p.Start)
	if err != nil {
		return booking{}, err
	}
	now := c.Now()
	if !now.Before(p.Deadline) {
		return booking{}, core.Fail(409, "QUOTE_EXPIRED", "مهلت این پیشنهاد تمام شده است.")
	}
	if !within(hours, p.Start, p.snapshot.Minutes, now) {
		return booking{}, occupied()
	}
	if _, err := c.Tx.Exec(ctx, `UPDATE proposals SET state='accepted' WHERE id=$1`, p.ID); err != nil {
		return booking{}, err
	}
	if err := c.Audit(ctx, entity("proposal", p.ID), map[string]string{"event": "accepted"}); err != nil {
		return booking{}, err
	}
	if err := s.transitionSlot(ctx, c, p.hold, "hold", "booked"); err != nil {
		return booking{}, err
	}
	if p.Request != 0 {
		tag, err := c.Tx.Exec(ctx, `UPDATE requests SET state='booked' WHERE id=$1 AND state='offered'`, p.Request)
		if err != nil {
			return booking{}, err
		}
		if tag.RowsAffected() != 1 {
			return booking{}, conflict()
		}
		return s.confirm(ctx, c, p.hold, nil, &p.Request, p.snapshot)
	}
	// The original slot stays booked until acceptance. An error in either
	// transition, the history write or any notification rolls back both.
	b, err := readBooking(ctx, c, p.Booking, true)
	if err != nil {
		return booking{}, err
	}
	if b.State != "confirmed" || b.Version != p.snapshot.BookingVersion || !b.Start.After(now) ||
		p.Rial != b.Rial || p.End.Sub(p.Start) != b.End.Sub(b.Start) {
		return booking{}, core.Stale()
	}
	if err := s.transitionSlot(ctx, c, b.slotID, "booked", "released"); err != nil {
		return booking{}, err
	}
	if _, err := c.Tx.Exec(ctx, `UPDATE bookings SET slot=$1,version=version+1 WHERE id=$2`, p.hold, b.ID); err != nil {
		return booking{}, err
	}
	return s.bookingEvent(ctx, c, b.ID, "moved")
}
