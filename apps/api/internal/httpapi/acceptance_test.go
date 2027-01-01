package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/vaghty/Link/apps/api/internal/billing"
)

const (
	submitDesign = `{"bid":1,"sid":1,"formVersion":1,"answers":{"design":"گل"}}`
	acceptOffer  = `{"action":"accept"}`
	decideOffer  = "post_proposals_proposal_decision"
)

func (f *fixture) requireDB(query string, args ...any) {
	f.t.Helper()
	var ok bool
	if err := f.pool.QueryRow(f.t.Context(), query, args...).Scan(&ok); err != nil {
		f.t.Fatal(err)
	}
	if !ok {
		f.t.Fatalf("database invariant failed: %s", query)
	}
}

func (f *fixture) requireProblem(actor int, op, path, body string, status int, code string) {
	f.t.Helper()
	s, data := f.request(1, actor, op, path, body, uuid.NewString(), 1)
	if s != status || field(string(data), "code") != code {
		f.t.Fatalf("%s expected %d %s, got HTTP %d", op, status, code, s)
	}
}

type intent struct {
	actor          int
	op, path, body string
}

// Fire independent intents at two real HTTP handlers. Both must finish before
// assertions or cleanup. Either serialization order is valid.
func (f *fixture) compete(a, b intent) (winner int, receipt string, conflict string) {
	f.t.Helper()
	pair := [2]intent{a, b}
	keys := [2]string{uuid.NewString(), uuid.NewString()}
	var status [2]int
	var data [2][]byte
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, c := range pair {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			status[i], data[i] = f.request(i, c.actor, c.op, c.path, c.body, keys[i], 1)
		}()
	}
	close(start)
	wg.Wait()
	if status[1] == 200 {
		winner = 1
	}
	loser := 1 - winner
	if status[winner] != 200 || (status[loser] != 409 && status[loser] != 412) {
		f.t.Fatalf("%s vs %s: expected one commit and one conflict, got %v", a.op, b.op, status)
	}
	c := pair[winner]
	s, replay := f.request(loser, c.actor, c.op, c.path, c.body, keys[winner], 1)
	var original, repeated any
	if s != 200 || json.Unmarshal(data[winner], &original) != nil || json.Unmarshal(replay, &repeated) != nil || !reflect.DeepEqual(original, repeated) {
		f.t.Fatalf("%s changed its receipt on cross-server replay", c.op)
	}
	f.requireDB(`SELECT count(*)=1 AND bool_and(key=$1 AND result IS NOT NULL) FROM commands WHERE key IN ($1,$2)`, keys[winner], keys[loser])
	return winner, string(data[winner]), field(string(data[loser]), "code")
}

func TestT05T06OffsetRaceAndAlternative(t *testing.T) {
	f := setup(t)
	f.login(2)
	f.login(3)
	f.exec("UPDATE offerings SET minutes=60 WHERE bid=1 AND sid=1 AND service=1")
	// 10:00 and 10:30 Tehran, each requesting a full hour.
	a := intent{2, "post_bookings", "/bookings", strings.Replace(reserve, "09:00", "06:30", 1)}
	b := intent{3, "post_bookings", "/bookings", strings.Replace(reserve, "09:00", "07:00", 1)}
	winner, receipt, conflict := f.compete(a, b)
	if conflict != "SLOT_TAKEN" {
		t.Fatal(conflict)
	}
	id := field(receipt, "booking")
	f.requireDB(`SELECT count(*)=1 AND bool_and(id::text=$1 AND customer=$2) FROM bookings WHERE id>=100`, id, 2+winner)
	f.requireDB(`SELECT count(*)=3 AND count(*) FILTER(WHERE topic='booking.reminder' AND recipient=$2)=1
		AND count(DISTINCT recipient) FILTER(WHERE topic='booking.confirmed' AND recipient IN (1,$2))=2
		FROM outbox WHERE entity=$1`, "booking:"+id, 2+winner)
	var accepted struct{ Start, End time.Time }
	var alternatives []struct{ Start, End time.Time }
	free := f.call(0, "get_pages_slug_slots", "/pages/ava/slots?day=2027-01-06&sid=1&service=1", "")
	if json.Unmarshal([]byte(receipt), &accepted) != nil || json.Unmarshal([]byte(free), &alternatives) != nil || accepted.End.Sub(accepted.Start) != time.Hour {
		t.Fatal("invalid booking or availability")
	}
	adjacent := false
	for _, slot := range alternatives {
		if slot.Start.Before(accepted.End) && slot.End.After(accepted.Start) {
			t.Fatal("overlapping alternative")
		}
		if slot.Start.Equal(accepted.End) && slot.End.Sub(slot.Start) == time.Hour {
			adjacent = true
		}
	}
	if !adjacent {
		t.Fatal("the next hour should be available")
	}
	alternative := strings.Replace(reserve, "2027-01-06T09:00:00Z", accepted.End.Format(time.RFC3339), 1)
	f.call(3-winner, "post_bookings", "/bookings", alternative)
}

func TestT08CompetingQuoteDecisions(t *testing.T) {
	f := setup(t)
	f.login(1)
	f.login(2)
	path := "/proposals/1/decision"
	w, receipt, conflict := f.compete(
		intent{2, decideOffer, path, acceptOffer},
		intent{1, decideOffer, path, `{"action":"withdraw"}`},
	)
	if conflict != "STATE_CHANGED" {
		t.Fatal(conflict)
	}
	f.requireProblem(2, decideOffer, path, acceptOffer, 409, "STATE_CHANGED")
	if w == 0 {
		if field(receipt, "state") != "accepted" {
			t.Fatal("missing accepted decision")
		}
		f.requireDB(`SELECT count(*)=1 FROM proposals p JOIN requests r ON r.id=p.request_id
			JOIN bookings b ON b.request_id=r.id JOIN slots s ON s.id=p.hold AND s.id=b.slot
			WHERE p.id=1 AND p.state='accepted' AND r.state='booked' AND s.kind='booked'
			AND b.state='confirmed' AND b.terms->>'rial'='30000000'`)
		f.requireDB(`SELECT count(*)=2 AND count(DISTINCT recipient)=2 FROM outbox
			WHERE topic='booking.confirmed' AND entity IN (SELECT 'booking:'||id FROM bookings WHERE request_id=1)`)
	} else {
		if field(receipt, "state") != "withdrawn" {
			t.Fatal("missing withdrawn decision")
		}
		f.requireDB(`SELECT p.state='withdrawn' AND r.state='pending' AND s.kind='released'
			AND NOT EXISTS(SELECT FROM bookings WHERE request_id=r.id)
			FROM proposals p JOIN requests r ON r.id=p.request_id JOIN slots s ON s.id=p.hold WHERE p.id=1`)
		f.requireDB(`SELECT count(*)=1 FROM outbox WHERE topic='proposal.withdrawn' AND entity='proposal:1' AND recipient=2`)
	}
}

func TestT09T10CancellationDuringMove(t *testing.T) {
	f := setup(t)
	f.login(1)
	f.login(2)
	p := f.call(2, "post_bookings_booking_moves", "/bookings/1/moves", `{"version":1,"start":"2027-01-06T09:00:00Z"}`)
	path := "/proposals/" + field(p, "proposal") + "/decision"
	w, _, conflict := f.compete(
		intent{1, decideOffer, path, acceptOffer},
		intent{2, "post_bookings_booking_cancel", "/bookings/1/cancel", `{"version":1}`},
	)
	if w == 0 {
		if conflict != "VERSION_CHANGED" {
			t.Fatal(conflict)
		}
		f.requireDB(`SELECT b.version=2 AND b.state='confirmed' AND p.state='accepted' AND b.slot=p.hold
			AND s.kind='booked' AND (SELECT kind FROM slots WHERE id=1)='released'
			FROM bookings b JOIN proposals p ON b.id=p.booking_id JOIN slots s ON s.id=b.slot WHERE b.id=1`)
		// A caller must review the moved appointment before cancelling it.
		f.call(2, "post_bookings_booking_cancel", "/bookings/1/cancel", `{"version":2}`, 2)
	} else if conflict != "STATE_CHANGED" {
		t.Fatal(conflict)
	}
	f.requireProblem(1, decideOffer, path, acceptOffer, 409, "STATE_CHANGED")
	f.requireDB(`SELECT b.state='cancelled' AND p.state<>'open' AND s.kind='released'
		AND (SELECT kind FROM slots WHERE id=1)='released'
		FROM bookings b JOIN proposals p ON b.id=p.booking_id JOIN slots s ON s.id=p.hold WHERE b.id=1`)
	f.requireDB(`SELECT count(*)=2 AND count(DISTINCT recipient)=2 FROM outbox WHERE topic='booking.cancelled' AND entity='booking:1'`)
}

func TestT24FailureBeforeBookingAndDuringNotification(t *testing.T) {
	f := setup(t)
	f.login(2)
	key := uuid.NewString()
	// The disposable schema allows fault injection on either side of the
	// booking write without any test hooks in the application.
	for _, fault := range []struct{ table, check string }{
		{"bookings", "state <> 'confirmed'"},
		{"outbox", "topic <> 'booking.confirmed' OR recipient <> 1"},
	} {
		f.exec("ALTER TABLE " + fault.table + " ADD CONSTRAINT inject_failure CHECK(" + fault.check + ") NOT VALID")
		s, _ := f.request(0, 2, "post_bookings", "/bookings", reserve, key, 1)
		if s != 422 {
			t.Fatalf("%s constraint expected a rejected transaction, got %d", fault.table, s)
		}
		f.requireDB(`SELECT NOT EXISTS(SELECT FROM slots WHERE id>=100)
			AND NOT EXISTS(SELECT FROM bookings WHERE id>=100)
			AND NOT EXISTS(SELECT FROM audit WHERE action='post_bookings')
			AND NOT EXISTS(SELECT FROM commands WHERE key=$1)
			AND (SELECT count(*) FROM outbox)=1`, key)
		f.exec("ALTER TABLE " + fault.table + " DROP CONSTRAINT inject_failure")
	}
	s, _ := f.request(1, 2, "post_bookings", "/bookings", reserve, key, 1)
	if s != 200 {
		t.Fatalf("rolled back command blocked retry: %d", s)
	}
	f.requireDB(`SELECT count(*)=1 FROM bookings b JOIN slots s ON s.id=b.slot
		JOIN commands c ON c.result->>'booking'=b.id::text
		WHERE c.key=$1 AND b.state='confirmed' AND s.kind='booked'`, key)
	f.requireDB(`SELECT count(*)=2 FROM outbox WHERE topic='booking.confirmed' AND entity<>'booking:1'`)
}

func (f *fixture) settleSubscription(owner int, bid string) {
	f.t.Helper()
	body := fmt.Sprintf(`{"bid":%s,"version":1,"term":"month","gateway":"vandar"}`, bid)
	o := f.call(owner, "post_orders", "/orders", body)
	order := field(o, "order")
	worker := billing.Worker{Pool: f.pool, Now: func() time.Time { return f.now }, Gateways: billing.SyntheticGateways()}
	run := func() {
		f.t.Helper()
		if worked, err := worker.RunOnce(f.t.Context()); err != nil || !worked {
			f.t.Fatalf("billing worker worked=%t err=%v", worked, err)
		}
	}
	run()
	f.requireDB(`SELECT NOT EXISTS(SELECT FROM grants WHERE order_id=$1)`, order)
	f.call(owner, "post_orders_order_check", "/orders/"+order+"/check", "")
	run()
	f.requireDB(`SELECT count(*)=1 FROM grants g JOIN orders o ON o.id=g.order_id
		JOIN receipts r ON (r.order_id,r.gateway,r.ref)=(g.order_id,g.gateway,g.ref)
		WHERE o.id=$1 AND o.status='paid' AND r.verified_rial=o.rial AND g.starts=$2 AND g.ends>$2`, order, f.now)
}

func TestT01T03T04PaidFormOnlyDraft(t *testing.T) {
	f := setup(t)
	f.login(3)
	f.login(2)
	f.requireDB(`SELECT NOT EXISTS(SELECT FROM bookings WHERE id>=100) AND NOT EXISTS(SELECT FROM requests WHERE id>=100)`)
	b := f.call(3, "post_businesses", "/businesses", `{"name":"طرح آزمایشی","slug":"form-only","category":"tattoo"}`)
	bid, sid := field(b, "bid"), field(b, "sid")
	path := "/owner/" + bid
	f.call(3, "get_owner_bid_preview", path+"/preview", "")
	f.requireProblem(2, "get_owner_bid_preview", path+"/preview", "", 404, "NOT_FOUND")
	f.requireProblem(0, "get_pages_slug", "/pages/form-only", "", 404, "NOT_FOUND")
	f.call(3, "put_owner_bid_profile", path+"/profile", `{"version":1,"address":"نشانی ساختگی","lat":35.72,"lon":51.4}`)
	f.call(3, "put_owner_bid_schedule", path+"/schedule", fmt.Sprintf(`{"version":1,"sid":%s,"weekly":[{"day":"sun","windows":["09:00-17:00"]}],"exceptions":[]}`, sid))
	f.call(3, "put_owner_bid_form", path+"/form", `{"version":0,"questions":[{"key":"design","label":"طرح","kind":"text","required":true}],"active":true}`, 0)
	const publish = `{"published":true,"calendarOpen":true,"version":2}`
	s, problem := f.request(1, 3, "put_owner_bid_publication", path+"/publication", publish, uuid.NewString(), 2)
	if s != 409 || field(string(problem), "code") != "NOT_READY" {
		t.Fatal("unpaid publication was not blocked by the checklist")
	}
	f.settleSubscription(3, bid)
	f.requireProblem(0, "get_pages_slug", "/pages/form-only", "", 404, "NOT_FOUND")
	f.call(3, "put_owner_bid_publication", path+"/publication", publish, 2)
	page := f.call(0, "get_pages_slug", "/pages/form-only", "")
	if field(page, "services") != "[]" || field(page, "sid") != sid {
		t.Fatal("unexpected offering or specialist")
	}
	var result struct {
		Form struct {
			Active  bool
			Version int
		}
	}
	if err := json.Unmarshal([]byte(page), &result); err != nil || !result.Form.Active || result.Form.Version != 1 {
		t.Fatal("published page missing the active form")
	}
	body := fmt.Sprintf(`{"bid":%s,"sid":%s,"formVersion":1,"answers":{"design":"طرح گل"}}`, bid, sid)
	r := f.call(2, "post_requests", "/requests", body)
	if field(r, "state") != "pending" {
		t.Fatal("form-only request failed")
	}
	f.requireDB(`SELECT NOT EXISTS(SELECT FROM services WHERE bid::text=$1) AND NOT EXISTS(SELECT FROM slots WHERE bid::text=$1)`, bid)
}

// Stale success responses must never be reusable past the subscription boundary.
func (f *fixture) publicStatus(replica, expected int) {
	f.t.Helper()
	res, err := f.clients[0].Get(f.urls[replica] + "/v1/pages/ava")
	if err != nil {
		f.t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != expected || !strings.Contains(res.Header.Get("Cache-Control"), "no-store") {
		f.t.Fatalf("replica %d: status=%d cache=%q", replica, res.StatusCode, res.Header.Get("Cache-Control"))
	}
}

func TestT15T19PublicGraceBoundary(t *testing.T) {
	f := setup(t)
	f.now = time.Date(2027, 1, 20, 23, 59, 59, 0, time.UTC)
	f.login(1)
	f.login(2)
	for i := range 2 {
		f.publicStatus(i, http.StatusOK)
	}
	body := strings.Replace(reserve, "2027-01-06", "2027-01-21", 1)
	b := f.call(2, "post_bookings", "/bookings", body)
	r := f.call(2, "post_requests", "/requests", submitDesign)
	p := f.call(1, "post_requests_request_quotes", "/requests/"+field(r, "request")+"/quotes",
		`{"title":"طرح","minutes":45,"start":"2027-01-21T11:00:00Z","rial":5000000}`)
	f.now = f.now.Add(time.Second)
	if field(p, "deadline") != f.now.Format(time.RFC3339) {
		t.Fatal("new quote outlived publication")
	}
	for i := range 2 {
		f.publicStatus(i, http.StatusNotFound)
	}
	f.requireProblem(0, "get_pages_slug_slots", "/pages/ava/slots?day=2027-01-21&sid=1&service=1", "", 404, "NOT_FOUND")
	f.requireProblem(2, "post_bookings", "/bookings", strings.Replace(body, "09:00", "07:00", 1), 409, "PAGE_UNAVAILABLE")
	f.requireProblem(2, "post_requests", "/requests", submitDesign, 409, "PAGE_UNAVAILABLE")
	f.requireProblem(2, decideOffer, "/proposals/"+field(p, "proposal")+"/decision", acceptOffer, 409, "QUOTE_EXPIRED")
	path := "/bookings/" + field(b, "booking")
	if field(f.call(2, "get_bookings_booking", path, ""), "state") != "confirmed" {
		t.Fatal("expiry cancelled an existing booking")
	}
	f.call(2, "post_bookings_booking_cancel", path+"/cancel", `{"version":1}`)
	f.requireDB(`SELECT b.state='cancelled' AND s.kind='released' FROM bookings b JOIN slots s ON s.id=b.slot WHERE b.id::text=$1`, field(b, "booking"))
	f.requireDB(`SELECT p.state='expired' AND s.kind='released' FROM proposals p JOIN slots s ON s.id=p.hold WHERE p.id::text=$1`, field(p, "proposal"))
}

func TestT20RenewalRestoresOriginalPage(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		day       int
		suspended bool
	}{
		{"grace", 18, false}, {"expired", 21, false}, {"suspended", 21, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f := setup(t)
			f.now = time.Date(2027, 1, scenario.day, 8, 0, 0, 0, time.UTC)
			f.login(1)
			f.login(2)
			// The original fixture contains an unrelated unresolved payment.
			f.exec("UPDATE attempts SET state='failed' WHERE state='checking'; UPDATE orders SET status='failed' WHERE status='checking'")
			if scenario.suspended {
				f.login(4)
				f.call(4, "put_admin_businesses_bid", "/admin/businesses/1", `{"enabled":false,"reason":"بررسی"}`)
			}
			if scenario.day == 18 {
				f.publicStatus(0, http.StatusOK)
			} else {
				f.publicStatus(0, http.StatusNotFound)
			}
			f.settleSubscription(1, "1")
			if scenario.suspended {
				f.publicStatus(1, http.StatusNotFound)
				f.requireProblem(2, "post_requests", "/requests", submitDesign, 409, "PAGE_UNAVAILABLE")
				if field(f.call(1, "get_owner_bid_subscription", "/owner/1/subscription", ""), "status") != "suspended" {
					t.Fatal("renewal cleared administrative suspension")
				}
				f.call(4, "put_admin_businesses_bid", "/admin/businesses/1", `{"enabled":true,"reason":"بررسی شد"}`, 2)
			}
			f.publicStatus(1, http.StatusOK)
			page := f.call(0, "get_pages_slug", "/pages/ava", "")
			var got struct {
				Business struct {
					Bid          int
					Name, Status string
				}
				Profile  struct{ Address string }
				Services []struct{ Sid, Service int }
			}
			if err := json.Unmarshal([]byte(page), &got); err != nil || got.Business.Bid != 1 || got.Business.Name != "استودیو آوا" ||
				got.Business.Status != "active" || got.Profile.Address != "تهران، نشانی نمونه" ||
				len(got.Services) != 1 || got.Services[0].Sid != 1 || got.Services[0].Service != 1 {
				t.Fatal("renewal changed public identity, address or default specialist")
			}
			f.call(2, "post_requests", "/requests", submitDesign)
			f.call(2, "post_bookings", "/bookings", strings.Replace(reserve, "2027-01-06", "2027-01-23", 1))
		})
	}
}

func TestT16ReportedRatingStaysPublic(t *testing.T) {
	f := setup(t)
	f.login(1)
	f.login(2)
	f.requireProblem(2, "put_bookings_booking_review", "/bookings/1/review", `{"stars":1}`, 409, "STATE_CHANGED")
	// The seed review was already reported, so create a fresh review.
	f.call(2, "delete_bookings_booking_review", "/bookings/2/review", "")
	f.call(2, "put_bookings_booking_review", "/bookings/2/review", `{"stars":1,"body":"نیاز به بهبود"}`)
	check := func() {
		t.Helper()
		page := f.call(0, "get_pages_slug", "/pages/ava", "")
		if field(page, "count") != "1" || field(page, "rating") != "1" {
			t.Fatal("unexpected published review aggregate")
		}
	}
	check()
	f.call(1, "post_bookings_booking_report", "/bookings/2/report", `{"reason":"بازبینی نظر"}`)
	f.requireDB(`SELECT reported AND NOT hidden FROM reviews WHERE booking_id=2`)
	check()
}

func TestT22RuleRevisionAcrossServers(t *testing.T) {
	f := setup(t)
	f.login(4)
	f.login(2)
	word := f.call(4, "post_admin_rules", "/admin/rules", `{"text":"کیف","mode":"word","active":true}`)
	answer := func(v string) string { return strings.Replace(submitDesign, "گل", v, 1) }
	const allowed = "کیفیت"
	status, _ := f.request(1, 2, "post_requests", "/requests", answer(allowed), uuid.NewString(), 1)
	if status != 200 {
		t.Fatal("whole-word rule blocked a substring")
	}
	f.requireProblem(2, "post_requests", "/requests", answer("طرح كِـي‌ف"), 422, "CONTENT_BLOCKED")
	f.call(4, "put_admin_rules_rule", "/admin/rules/"+field(word, "rule"), `{"text":"کیف","mode":"sequence","active":true}`)
	f.requireProblem(2, "post_requests", "/requests", answer(allowed), 422, "CONTENT_BLOCKED")
	f.call(4, "post_admin_rules", "/admin/rules", `{"text":"InkTest","mode":"sequence","active":true}`)
	f.requireProblem(2, "post_requests", "/requests", answer("طرح inK‌TEST"), 422, "CONTENT_BLOCKED")
	f.requireDB(`SELECT count(*)=1 AND bool_and(answers->>'design'=$1) FROM requests WHERE id>=100`, allowed)
}

func TestT06T25LostHTTPResponseAfterCommit(t *testing.T) {
	f := setup(t)
	f.login(2)
	key := uuid.NewString()
	api := Server{Pool: f.pool, Now: func() time.Time { return f.now }, Origin: "http://localhost:3000", Handlers: Modules()}
	router := api.Router()
	// Buffer the real response, then lose the connection before any bytes
	// reach the client. The first server must be offline for the retry.
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		router.ServeHTTP(httptest.NewRecorder(), r)
		panic(http.ErrAbortHandler)
	}))
	t.Cleanup(server.Close)
	req, err := http.NewRequestWithContext(t.Context(), "POST", server.URL+"/v1/bookings", strings.NewReader(reserve))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	if res, err := f.clients[2].Do(req); err == nil {
		res.Body.Close()
		t.Fatal("expected connection loss")
	}
	server.Close()
	var booked string
	if err := f.pool.QueryRow(t.Context(), `SELECT result->>'booking' FROM commands WHERE key=$1 AND actor=2`, key).Scan(&booked); err != nil {
		t.Fatal(err)
	}
	status, receipt := f.request(1, 2, "post_bookings", "/bookings", reserve, key, 1)
	if status != 200 || field(string(receipt), "booking") != booked {
		t.Fatal("second server could not recover committed booking for original session")
	}
	f.requireDB(`SELECT (SELECT count(*) FROM bookings WHERE id>=100)=1 AND (SELECT count(*) FROM audit WHERE action='post_bookings')=1
		AND (SELECT count(*) FROM outbox WHERE entity=$1 AND topic='booking.confirmed')=2`, "booking:"+booked)
}

func TestT14T27AccountSwitchInSameCookieJar(t *testing.T) {
	f := setup(t)
	f.login(2)
	r := f.call(2, "post_requests", "/requests", submitDesign)
	path := "/requests/" + field(r, "request")
	f.call(2, "get_requests_request", path, "")
	f.clients[3] = f.clients[2]
	f.login(3)
	f.requireProblem(3, "get_requests_request", path, "", 404, "NOT_FOUND")
	f.requireProblem(3, "get_bookings_booking", "/bookings/1", "", 404, "NOT_FOUND")
	if f.call(3, "get_requests", "/requests", "") != "[]" {
		t.Fatal("previous customer's requests survived account switch")
	}
	f.requireDB(`SELECT count(*)=1 AND bool_and(revoked_at IS NOT NULL) FROM sessions WHERE actor=2`)
}
