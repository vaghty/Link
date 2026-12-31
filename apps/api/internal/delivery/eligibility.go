package delivery

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Retries may run after cancellation, a specialist losing access, or a newer
// renewal. Re-check the recipient and version before each external dispatch.
func (e event) eligible(ctx context.Context, tx pgx.Tx, now time.Time) (bool, error) {
	if titles[e.topic] == "" || e.recipient <= 0 {
		return false, nil
	}
	kind, id, ok := strings.Cut(e.entity, ":")
	if !ok || destination(e.entity, e.role) == "/notifications" {
		return false, nil
	}
	var result bool
	var err error
	switch kind {
	case "booking":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM bookings b JOIN specialists s ON s.id=b.sid JOIN slots t ON (t.bid,t.sid,t.id)=(b.bid,b.sid,b.slot)
            WHERE b.id=$1 AND b.version=$2 AND (b.customer=$3 OR (s.actor=$3 AND s.active))
            AND (NOT $4 OR (b.state='confirmed' AND t.kind='booked' AND b.customer=$3 AND lower(t.span)>$5))
        )`, id, e.version, e.recipient, e.topic == "booking.reminder", now).Scan(&result)
	case "request":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM requests r JOIN specialists s ON s.id=r.sid
            WHERE r.id=$1 AND (r.customer=$2 OR (s.actor=$2 AND s.active))
            AND (NOT $3 OR r.state='pending')
        )`, id, e.recipient, e.topic == "request.submitted").Scan(&result)
	case "proposal":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM proposals p JOIN specialists s ON s.id=p.sid
            LEFT JOIN requests r ON r.id=p.request_id LEFT JOIN bookings b ON b.id=p.booking_id
            WHERE p.id=$1 AND (coalesce(r.customer,b.customer)=$2 OR (s.actor=$2 AND s.active))
            AND (NOT $3 OR (p.state='open' AND p.deadline>$4))
        )`, id, e.recipient, e.topic == "proposal.opened", now).Scan(&result)
	case "order":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM grants g JOIN businesses b ON b.id=g.bid
            WHERE g.order_id=$1 AND b.owner_id=$2 AND ($3 OR
            (g.ends<=$4 AND g.ends+interval '168 hours'>$4 AND NOT EXISTS (
                SELECT 1 FROM grants n WHERE n.bid=g.bid AND n.ends>g.ends)))
        )`, id, e.recipient, e.topic == "subscription.extended", now).Scan(&result)
	}
	return result, err
}
