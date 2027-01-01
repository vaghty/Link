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
	if !ok || !strings.HasPrefix(e.topic, kind+".") && kind != "order" || destination(e.entity, e.role) == "/notifications" {
		return false, nil
	}
	var result bool
	var err error
	switch kind {
	case "booking":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM bookings b JOIN specialists s ON s.id=b.sid JOIN slots t ON (t.bid,t.sid,t.id)=(b.bid,b.sid,b.slot)
            WHERE b.id=$1 AND b.version=$2 AND (b.customer=$3 OR (s.actor=$3 AND s.active))
            AND b.state=CASE WHEN $6 IN ('confirmed','moved','reminder') THEN 'confirmed' ELSE $6 END
            AND (NOT $4 OR (b.state='confirmed' AND t.kind='booked' AND b.customer=$3 AND lower(t.span)>$5))
        )`, id, e.version, e.recipient, e.topic == "booking.reminder", now, strings.TrimPrefix(e.topic, "booking.")).Scan(&result)
	case "request":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM requests r JOIN specialists s ON s.id=r.sid
            WHERE r.id=$1 AND (r.customer=$2 OR (s.actor=$2 AND s.active))
            AND r.state=CASE WHEN $3='submitted' THEN 'pending' ELSE $3 END AND r.form_version=$4
        )`, id, e.recipient, strings.TrimPrefix(e.topic, "request."), e.version).Scan(&result)
	case "proposal":
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM proposals p JOIN specialists s ON s.id=p.sid
            LEFT JOIN requests r ON r.id=p.request_id LEFT JOIN bookings b ON b.id=p.booking_id
            WHERE p.id=$1 AND (coalesce(r.customer,b.customer)=$2 OR (s.actor=$2 AND s.active))
            AND p.id=$5 AND p.state=CASE WHEN $3='opened' THEN 'open' ELSE $3 END
            AND ($3<>'opened' OR (p.author<>$2 AND p.deadline>$4))
        )`, id, e.recipient, strings.TrimPrefix(e.topic, "proposal."), now, e.version).Scan(&result)
	case "order":
		if !strings.HasPrefix(e.topic, "subscription.") {
			return false, nil
		}
		err = tx.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM grants g JOIN businesses b ON b.id=g.bid
            WHERE g.order_id=$1 AND b.owner_id=$2 AND ($3 OR
            (g.ends<=$4 AND g.ends+interval '168 hours'>$4 AND NOT EXISTS (
                SELECT 1 FROM grants n WHERE n.bid=g.bid AND n.ends>g.ends)))
        )`, id, e.recipient, e.topic == "subscription.extended", now).Scan(&result)
	}
	return result, err
}
