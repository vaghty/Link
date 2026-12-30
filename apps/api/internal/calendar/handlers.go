package calendar

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

func Handlers() map[string]core.Handler {
	return map[string]core.Handler{
		"get_owner_bid_schedule":            getSchedule,
		"put_owner_bid_schedule":            putSchedule,
		"get_owner_bid_form":                getForm,
		"put_owner_bid_form":                putForm,
		"get_admin_businesses_bid_form":     getForm,
		"get_pages_slug_slots":              availability,
		"get_owner_bid_availability":        availability,
		"get_bookings_booking_availability": availability,
		"post_bookings":                     reserve,
		"get_bookings":                      listBookings,
		"get_owner_bid_bookings":            listBookings,
		"get_bookings_booking":              getBooking,
		"post_bookings_booking_cancel":      changeBooking,
		"post_bookings_booking_moves":       changeBooking,
		"post_bookings_booking_outcome":     changeBooking,
		"put_bookings_booking_review":       review,
		"delete_bookings_booking_review":    review,
		"put_bookings_booking_reply":        review,
		"post_bookings_booking_report":      review,
		"post_requests":                     submit,
		"get_requests":                      listRequests,
		"get_owner_bid_requests":            listRequests,
		"get_requests_request":              getRequest,
		"post_requests_request_decline":     changeRequest,
		"post_requests_request_withdraw":    changeRequest,
		"post_requests_request_quotes":      changeRequest,
		"get_proposals_proposal":            getProposal,
		"post_proposals_proposal_decision":  decide,
	}
}

func conflict() error {
	return core.Fail(409, "STATE_CHANGED", "وضعیت تغییر کرده است. دوباره بررسی کن.")
}
func occupied() error {
	return core.Fail(409, "SLOT_TAKEN", "این ساعت پر شد. یک زمان دیگر انتخاب کن.")
}
func unavailable() error {
	return core.Fail(409, "PAGE_UNAVAILABLE", "این صفحه فعلاً نوبت نمی‌پذیرد.")
}
func resolve(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return core.Missing()
	}
	return err
}

type calendarKey struct{ bid, sid int64 }
type diary struct {
	calendarKey
	owner, specialist                  int64
	name, address                      string
	active, published, open, suspended bool
	paidUntil                          *time.Time
}

func (d diary) accepts(now time.Time) bool {
	return d.active && d.owner == d.specialist && d.published && d.open && !d.suspended &&
		d.paidUntil != nil && now.Before(d.paidUntil.Add(168*time.Hour))
}

// All writes use the same lock order: command (caller), business, specialist,
// offering, then individual appointments. Two calendars may share a business.
// The tenant id from the URL alone never confers access.
func loadDiary(ctx context.Context, c *core.Call, key calendarKey, lock bool) (diary, error) {
	d := diary{calendarKey: key}
	businessSQL := `SELECT owner_id,name,coalesce(address,''),published,calendar_open,suspended
        FROM businesses WHERE id=$1`
	specialistSQL := `SELECT actor,active FROM specialists WHERE bid=$1 AND id=$2`
	if lock {
		businessSQL += " FOR SHARE"
		specialistSQL += " FOR UPDATE"
	}
	if err := c.Tx.QueryRow(ctx, businessSQL, key.bid).Scan(&d.owner, &d.name, &d.address, &d.published, &d.open, &d.suspended); err != nil {
		return d, resolve(err)
	}
	if err := c.Tx.QueryRow(ctx, specialistSQL, key.bid, key.sid).Scan(&d.specialist, &d.active); err != nil {
		return d, resolve(err)
	}
	err := c.Tx.QueryRow(ctx, `SELECT max(ends) FROM grants WHERE bid=$1 AND starts<=$2`, key.bid, c.Now()).Scan(&d.paidUntil)
	return d, err
}

type scope struct {
	diary
	customer int64
}

func (s scope) isProvider(actor int64) bool {
	return actor == s.specialist && s.active
}

func (s scope) other(actor int64) int64 {
	if actor == s.customer {
		return s.specialist
	}
	return s.customer
}

// Resolve by global ID, recheck membership under lock, then reread mutable state.
// A different specialist of the same business cannot inspect a customer's answers.
func parties(ctx context.Context, c *core.Call, kind string, id int64, lock bool) (scope, error) {
	var statement string
	switch kind {
	case "booking":
		statement = `SELECT bid,sid,customer FROM bookings WHERE id=$1`
	case "request":
		statement = `SELECT bid,sid,customer FROM requests WHERE id=$1`
	case "proposal":
		statement = `SELECT p.bid,p.sid,coalesce(b.customer,r.customer) FROM proposals p
        LEFT JOIN bookings b ON b.id=p.booking_id LEFT JOIN requests r ON r.id=p.request_id WHERE p.id=$1`
	default:
		return scope{}, core.Missing()
	}
	var s scope
	var key calendarKey
	if err := c.Tx.QueryRow(ctx, statement, id).Scan(&key.bid, &key.sid, &s.customer); err != nil {
		return s, resolve(err)
	}
	d, err := loadDiary(ctx, c, key, lock)
	if err != nil {
		return s, err
	}
	s.diary = d
	if s.customer != c.Actor && !s.isProvider(c.Actor) {
		return s, core.Missing()
	}
	return s, nil
}

func (s scope) emit(ctx context.Context, c *core.Call, topic, entity string, version int64, recipients ...int64) error {
	for _, user := range recipients {
		role := "customer"
		if user == s.specialist {
			if !s.active {
				continue
			}
			role = "specialist"
		}
		data := map[string]any{"version": version, "role": role}
		if err := c.Emit(ctx, topic, entity, user, data); err != nil {
			return err
		}
	}
	return nil
}

func entity(kind string, id int64) string { return fmt.Sprintf("%s:%d", kind, id) }
