package calendar

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/vaghty/Link/apps/api/internal/core"
)

type feedback struct {
	Booking int64  `json:"booking"`
	Stars   int    `json:"stars"`
	Body    string `json:"body,omitempty"`
	Reply   string `json:"reply,omitempty"`
	Version int64  `json:"version"`
}

func review(ctx context.Context, c *core.Call) (any, error) {
	s, b, err := existingBooking(ctx, c, true)
	if err != nil {
		return nil, err
	}
	if b.State != "done" {
		return nil, conflict()
	}
	var input struct {
		Stars        int
		Body, Reason string
	}
	if c.Op != "delete_bookings_booking_review" && json.Unmarshal(c.Body, &input) != nil {
		return nil, core.Invalid()
	}
	var out any
	switch c.Op {
	case "put_bookings_booking_review":
		if c.Actor != s.customer {
			return nil, core.Missing()
		}
		if input.Stars < 1 || input.Stars > 5 {
			return nil, core.Invalid()
		}
		_, err = c.Tx.Exec(ctx, `INSERT INTO reviews(bid,sid,booking_id,stars,body) VALUES($1,$2,$3,$4,nullif($5,''))
            ON CONFLICT (bid,sid,booking_id) DO UPDATE SET stars=excluded.stars,body=excluded.body,version=reviews.version+1`,
			s.bid, s.sid, b.ID, input.Stars, input.Body)
	case "delete_bookings_booking_review":
		if c.Actor != s.customer {
			return nil, core.Missing()
		}
		_, err = c.Tx.Exec(ctx, `DELETE FROM reviews WHERE booking_id=$1`, b.ID)
		out = map[string]string{"state": "ok"}
	case "put_bookings_booking_reply":
		if !s.isProvider(c.Actor) {
			return nil, core.Missing()
		}
		if strings.TrimSpace(input.Body) == "" {
			return nil, core.Invalid()
		}
		tag, e := c.Tx.Exec(ctx, `UPDATE reviews SET reply=$1,version=version+1 WHERE booking_id=$2 AND version=$3`, input.Body, b.ID, c.Version)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Stale()
		}
	case "post_bookings_booking_report":
		if !s.isProvider(c.Actor) {
			return nil, core.Missing()
		}
		if strings.TrimSpace(input.Reason) == "" {
			return nil, core.Invalid()
		}
		// Only moderation may change visibility or remove a rating from the average.
		tag, e := c.Tx.Exec(ctx, `UPDATE reviews SET report_reason=$1,reported=true,version=version+1 WHERE booking_id=$2`, input.Reason, b.ID)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Missing()
		}
		out = map[string]string{"state": "ok"}
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		f := feedback{Booking: b.ID}
		err = c.Tx.QueryRow(ctx, `SELECT stars,coalesce(body,''),coalesce(reply,''),version FROM reviews WHERE booking_id=$1`, b.ID).Scan(&f.Stars, &f.Body, &f.Reply, &f.Version)
		if err != nil {
			return nil, resolve(err)
		}
		out = f
	}
	return out, c.Audit(ctx, entity("review", b.ID), map[string]any{"action": c.Op})
}
