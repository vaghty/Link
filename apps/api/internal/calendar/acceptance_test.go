package calendar

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestT21IndependentSpecialistBookings(t *testing.T) {
	f := setup(t)
	first := f.source(false)
	// Only the default specialist can be selected publicly in this release.
	// Exercise the second seeded calendar through the same capacity and
	// confirmation primitives, without creating a new customer-facing route.
	f.call(3, "post_bookings", strings.Replace(reserveInput, `"sid":1`, `"sid":3`, 1), "PAGE_UNAVAILABLE")
	c := f.Call
	c.Op, c.Actor = "post_bookings", 3
	d, err := loadDiary(f.ctx, &c, calendarKey{bid: 1, sid: 3}, true)
	if err != nil {
		t.Fatal(err)
	}
	service := int64(1)
	terms, err := d.offering(f.ctx, &c, service, true)
	if err != nil {
		t.Fatal(err)
	}
	slotID, err := d.occupy(f.ctx, &c, first.Start, terms.Minutes, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := (scope{d, c.Actor}).confirm(f.ctx, &c, slotID, &service, nil, terms)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID || first.Sid == second.Sid || !second.Start.Equal(first.Start) ||
		second.End.Sub(second.Start) != time.Hour || second.Rial != 5600000 {
		t.Fatal("the second calendar lost its own capacity or agreed terms")
	}
	for _, check := range []struct{ actor, own, other int64 }{
		{1, first.ID, second.ID}, {6, second.ID, first.ID},
	} {
		found := false
		for _, row := range f.call(check.actor, "get_owner_bid_bookings", "", "").([]booking) {
			if row.ID == check.other {
				t.Fatal("another specialist's booking appeared in the agenda")
			}
			if row.ID == check.own {
				found = true
			}
		}
		if !found {
			t.Fatal("specialist cannot see their own booking")
		}
		f.target("booking", check.own)
		f.call(check.actor, "get_bookings_booking", "", "")
		f.target("booking", check.other)
		f.call(check.actor, "get_bookings_booking", "", "NOT_FOUND")
		f.call(check.actor, cancelOp, `{"version":1}`, "NOT_FOUND")
	}
	f.target("booking", second.ID)
	f.call(6, cancelOp, `{"version":1}`, "")
	f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, second.slotID)
	f.assert(`SELECT kind='booked' FROM slots WHERE id=$1`, first.slotID)
	f.call(3, "post_bookings", reserveInput, "23P01")
}

func TestT08ExpiredQuoteReclaimedByWriter(t *testing.T) {
	f := setup(t)
	r := f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	p := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	body := strings.Replace(reserveInput, "10:00", "10:30", 1)
	f.now = p.Deadline.Add(-time.Second)
	f.call(3, "post_bookings", body, "23P01")
	f.now = p.Deadline
	// No expiry worker is running. The next reservation must reclaim the
	// hold atomically and the old decision link must stay closed.
	next := f.call(3, "post_bookings", body, "").(booking)
	f.call(2, decisionOp, acceptInput, "QUOTE_EXPIRED")
	f.assert(`SELECT p.state='expired' AND r.state='expired' AND s.kind='released'
		FROM proposals p JOIN requests r ON r.id=p.request_id JOIN slots s ON s.id=p.hold WHERE p.id=$1`, p.ID)
	f.assert(`SELECT count(*)=0 FROM bookings WHERE request_id=$1`, r.ID)
	f.assert(`SELECT kind='booked' FROM slots WHERE id=$1`, next.slotID)
	f.assert(`SELECT count(*)=2 AND count(DISTINCT recipient)=2 FROM outbox WHERE entity=$1 AND topic='proposal.expired'`, entity("proposal", p.ID))
}

func TestT24FailedQuoteAcceptancePreservesOffer(t *testing.T) {
	f := setup(t)
	r := f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	p := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	// A duplicate outbox identifier fails after the hold has been promoted.
	duplicate := uuid.NewString()
	f.ID = func() string { return duplicate }
	f.call(2, decisionOp, acceptInput, "23505")
	f.assert(`SELECT p.state='open' AND r.state='offered' AND s.kind='hold' AND s.expires=p.deadline
		FROM proposals p JOIN requests r ON r.id=p.request_id JOIN slots s ON s.id=p.hold WHERE p.id=$1`, p.ID)
	f.assert(`SELECT NOT EXISTS(SELECT FROM bookings WHERE request_id=$1)
		AND NOT EXISTS(SELECT FROM outbox WHERE id=$2)
		AND NOT EXISTS(SELECT FROM audit WHERE action=$3)`, r.ID, duplicate, decisionOp)
	f.ID = uuid.NewString
	f.call(2, decisionOp, acceptInput, "")
	f.assert(`SELECT count(*)=1 FROM bookings WHERE request_id=$1 AND slot=$2 AND state='confirmed'`, r.ID, p.hold)
}
