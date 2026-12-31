// Package delivery owns the account inbox and durable channel delivery.
package delivery

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

func Handlers() map[string]core.Handler {
	return map[string]core.Handler{"get_notifications": inbox, "post_notifications_event_seen": seen}
}

var titles = map[string]string{
	"booking.confirmed":     "نوبت ثبت شد",
	"booking.moved":         "زمان نوبت تغییر کرد",
	"booking.cancelled":     "نوبت لغو شد",
	"booking.reminder":      "یادآوری نوبت",
	"booking.done":          "انجام نوبت ثبت شد",
	"booking.absent":        "عدم حضور ثبت شد",
	"proposal.opened":       "پیشنهاد تازه",
	"proposal.expired":      "مهلت پیشنهاد تمام شد",
	"proposal.withdrawn":    "پیشنهاد پس گرفته شد",
	"proposal.rejected":     "پیشنهاد رد شد",
	"request.submitted":     "درخواست تازه",
	"request.declined":      "درخواست رد شد",
	"request.withdrawn":     "درخواست پس گرفته شد",
	"subscription.extended": "خرید اشتراک تأیید شد",
	"subscription.grace":    "مهلت هفت‌روزهٔ تمدید شروع شد",
	"subscription.expiring": "مهلت تمدید رو به پایان است",
}

// Only reconstruct known internal destinations. Do not copy a URL or private
// form fields from event data into the notification or push payload.
func destination(entity, role string) string {
	kind, id, ok := strings.Cut(entity, ":")
	if !ok {
		return "/notifications"
	}
	if kind == "order" && len(id) == 36 && uuid.Validate(id) == nil {
		return "/owner/orders/" + id
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n < 1 {
		return "/notifications"
	}
	switch kind {
	case "booking":
		return "/appointments/" + id
	case "proposal":
		return "/proposals/" + id
	case "request":
		if role == "specialist" {
			return "/owner/requests/" + id
		}
		return "/me"
	}
	return "/notifications"
}

type notification struct {
	Event  string    `json:"event"`
	Title  string    `json:"title"`
	Target string    `json:"target"`
	Seen   bool      `json:"seen"`
	At     time.Time `json:"at"`
}

func inbox(ctx context.Context, c *core.Call) (any, error) {
	rows, err := c.Tx.Query(ctx, `SELECT o.id::text,o.topic,o.entity,coalesce(o.payload->>'role',''),d.seen_at IS NOT NULL, o.due
        FROM deliveries d JOIN outbox o ON o.id=d.event
        WHERE d.recipient=$1 AND d.channel='inbox' AND d.target='account'
        ORDER BY o.due DESC,o.id DESC LIMIT 51 OFFSET $2`, c.Actor, c.Offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (notification, error) {
		var n notification
		var topic, entity, role string
		err := row.Scan(&n.Event, &topic, &entity, &role, &n.Seen, &n.At)
		n.Title = titles[topic]
		if n.Title == "" {
			n.Title = "اعلان تازه"
		}
		n.Target = destination(entity, role)
		n.At = n.At.UTC()
		return n, err
	})
}

func seen(ctx context.Context, c *core.Call) (any, error) {
	tag, err := c.Tx.Exec(ctx, `UPDATE deliveries SET seen_at=coalesce(seen_at,$1)
        WHERE event=$2 AND recipient=$3 AND channel='inbox' AND target='account'`, c.Now(), c.Params["event"], c.Actor)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() != 1 {
		return nil, core.Missing()
	}
	return map[string]string{"state": "ok"}, nil
}
