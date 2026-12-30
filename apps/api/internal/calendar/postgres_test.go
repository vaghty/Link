package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type fixture struct {
	t   *testing.T
	ctx context.Context
	now time.Time
	core.Call
}

func setup(t *testing.T) *fixture {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required with synthetic seed")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tx.Rollback(context.Background()) })
	f := &fixture{t: t, ctx: ctx, now: instant("2027-01-03T08:00:00Z")}
	f.Call = core.Call{Tx: tx, Now: func() time.Time { return f.now }, ID: uuid.NewString, Version: 1, Params: map[string]string{"bid": "1", "service": "1", "sid": "1", "day": "2027-01-03", "minutes": "45", "slug": "ava"}}
	f.exec("SET LOCAL search_path=link,public")
	f.assert(`SELECT EXISTS(SELECT 1 FROM accounts WHERE id=2 AND mobile='test:customer')`)
	return f
}

func (f *fixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.Tx.Exec(f.ctx, query, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) assert(sql string, args ...any) {
	f.t.Helper()
	var result bool
	if err := f.Tx.QueryRow(f.ctx, sql, args...).Scan(&result); err != nil {
		f.t.Fatal(err)
	}
	if !result {
		f.t.Fatal(sql)
	}
}

func (f *fixture) target(name string, id int64) { f.Params[name] = strconv.FormatInt(id, 10) }

func (f *fixture) call(actor int64, op, body, want string) any {
	f.t.Helper()
	c := f.Call
	// Each handler gets its own transaction boundary. The outer transaction
	// rolls the entire synthetic scenario back, including injected failures.
	tx, err := f.Tx.Begin(f.ctx)
	if err != nil {
		f.t.Fatal(err)
	}
	c.Actor, c.Op, c.Body, c.Tx = actor, op, json.RawMessage(body), tx
	v, err := Handlers()[op](f.ctx, &c)
	if err != nil {
		if e := tx.Rollback(f.ctx); e != nil {
			f.t.Fatal(e)
		}
		var problem *core.Problem
		var pg *pgconn.PgError
		if want != "" && ((errors.As(err, &problem) && problem.Code == want) || (errors.As(err, &pg) && pg.Code == want)) {
			return nil
		}
		f.t.Fatalf("%s: got %v, expected %q", op, err, want)
	}
	if want != "" {
		f.t.Fatalf("%s: expected %q, succeeded", op, want)
	}
	if err := tx.Commit(f.ctx); err != nil {
		f.t.Fatal(err)
	}
	return v
}

const (
	reserveInput = `{"bid":1,"sid":1,"service":1,"version":1,"start":"2027-01-03T10:00:00Z"}`
	submitInput  = `{"bid":1,"sid":1,"formVersion":1,"answers":{"design":"آزمایشی"}}`
	quoteInput   = `{"title":"طرح","rial":30000000,"minutes":60,"start":"2027-01-03T10:30:00Z"}`
	moveInput    = `{"version":1,"start":"2027-01-04T08:00:00Z"}`
	decisionOp   = "post_proposals_proposal_decision"
	quoteOp      = "post_requests_request_quotes"
	moveOp       = "post_bookings_booking_moves"
	cancelOp     = "post_bookings_booking_cancel"
	outcomeOp    = "post_bookings_booking_outcome"
	acceptInput  = `{"action":"accept"}`
)

func TestT05T07T21Reserve(t *testing.T) {
	f := setup(t)
	for _, op := range []string{"get_pages_slug_slots", "get_owner_bid_availability"} {
		if len(f.call(1, op, "", "").([]slot)) == 0 {
			t.Fatal("no free times")
		}
	}
	f.Params["day"] = "2027-01-05"
	if len(f.call(0, "get_pages_slug_slots", "", "").([]slot)) != 0 {
		t.Fatal("holiday")
	}
	f.exec(`UPDATE exceptions SET windows='["10:00-10:45"]' WHERE bid=1 AND sid=1`)
	if len(f.call(0, "get_pages_slug_slots", "", "").([]slot)) != 1 {
		t.Fatal("exception")
	}
	f.Params["day"] = "2027-01-03"
	b := f.call(2, "post_bookings", reserveInput, "").(booking)
	if b.Rial != 4500000 || b.End.Sub(b.Start) != 45*time.Minute || b.Address == "" {
		t.Fatal("incorrect terms")
	}
	f.call(3, "post_bookings", reserveInput, "23P01")
	f.exec(`INSERT INTO slots(bid,sid,span,kind) SELECT bid,3,span,'booked' FROM slots WHERE id=$1`, b.slotID)
	f.target("booking", b.ID)
	f.call(6, "get_bookings_booking", "", "NOT_FOUND")
	if len(f.call(6, "get_owner_bid_bookings", "", "").([]booking)) != 0 {
		t.Fatal("wrong specialist")
	}
	if len(f.call(1, "get_owner_bid_bookings", "", "").([]booking)) == 0 || len(f.call(2, "get_bookings", "", "").([]booking)) == 0 {
		t.Fatal("bookings")
	}
	f.exec(`UPDATE offerings SET rial=5000000,version=2 WHERE bid=1 AND sid=1`)
	f.call(2, "post_bookings", reserveInput, "VERSION_CHANGED")
	if got := f.call(1, "get_bookings_booking", "", "").(booking); got.Rial != b.Rial {
		t.Fatal("price changed")
	}
}

func TestT08T14Request(t *testing.T) {
	f := setup(t)
	f.call(2, "post_requests", `{"bid":1,"sid":1,"formVersion":2,"answers":{}}`, "VERSION_CHANGED")
	r := f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	f.call(6, "get_requests_request", "", "NOT_FOUND")
	f.call(3, "get_requests_request", "", "NOT_FOUND")
	f.call(2, quoteOp, quoteInput, "NOT_FOUND")
	for _, op := range []string{"get_requests", "get_owner_bid_requests"} {
		actor := int64(2)
		if op == "get_owner_bid_requests" {
			actor = 1
		}
		list := f.call(actor, op, "", "").([]request)
		if len(list) == 0 || string(list[0].Answers) != "{}" || len(list[0].Questions) > 0 {
			t.Fatal("private inbox contents")
		}
	}
	f.exec(`UPDATE forms SET active=false WHERE bid=1`)
	if len(f.call(1, "get_requests_request", "", "").(request).Questions) == 0 {
		t.Fatal("missing original questions")
	}
	p := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	f.call(1, decisionOp, acceptInput, "FORBIDDEN")
	f.call(3, "get_proposals_proposal", "", "NOT_FOUND")
	f.call(1, quoteOp, `{"title":"طرح","rial":30000000,"minutes":45,"start":"2027-01-03T12:30:00Z"}`, "23P01")
	f.assert(`SELECT kind='hold' FROM slots WHERE id=$1`, p.hold)
	p2 := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.call(2, decisionOp, acceptInput, "STATE_CHANGED")
	f.target("proposal", p2.ID)
	if f.call(2, "get_proposals_proposal", "", "").(proposal).Mine {
		t.Fatal("sender")
	}
	f.now = p2.Deadline
	f.call(2, decisionOp, acceptInput, "QUOTE_EXPIRED")
	if err := Expire(f.ctx, &f.Call); err != nil {
		t.Fatal(err)
	}
	f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, p2.hold)
	p3 := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p3.ID)
	f.call(2, decisionOp, `{"action":"reject"}`, "")
	f.assert(`SELECT count(*)=0 FROM bookings WHERE request_id=$1`, r.ID)
	f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, p3.hold)
}

func (f *fixture) source(custom bool) booking {
	if !custom {
		return f.call(2, "post_bookings", reserveInput, "").(booking)
	}
	r := f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	p := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	b := f.call(2, decisionOp, acceptInput, "").(map[string]any)["booking"].(booking)
	f.call(2, decisionOp, acceptInput, "STATE_CHANGED")
	return b
}

func TestT09T10BothPartiesAndPaths(t *testing.T) {
	for _, custom := range []bool{true, false} {
		for _, author := range []int64{1, 2} {
			t.Run(fmt.Sprintf("custom=%t/author=%d", custom, author), func(t *testing.T) {
				f := setup(t)
				b := f.source(custom)
				f.target("booking", b.ID)
				if len(f.call(author, "get_bookings_booking_availability", "", "").([]slot)) == 0 {
					t.Fatal("no availability")
				}
				p := f.call(author, moveOp, moveInput, "").(proposal)
				f.target("proposal", p.ID)
				f.assert(`SELECT kind='booked' FROM slots WHERE id=$1`, b.slotID)
				f.call(author, decisionOp, acceptInput, "FORBIDDEN")
				f.call(3-author, decisionOp, `{"action":"reject"}`, "")
				f.assert(`SELECT kind='booked' FROM slots WHERE id=$1`, b.slotID)
				p = f.call(author, moveOp, moveInput, "").(proposal)
				f.target("proposal", p.ID)
				moved := f.call(3-author, decisionOp, acceptInput, "").(map[string]any)["booking"].(booking)
				if moved.ID != b.ID || moved.Version != 2 || !moved.Start.Equal(p.Start) || b.Rial != moved.Rial {
					t.Fatal("move failed")
				}
				f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, b.slotID)
				p = f.call(author, moveOp, `{"version":2,"start":"2027-01-04T06:00:00Z"}`, "").(proposal)
				f.target("proposal", p.ID)
				f.call(3-author, cancelOp, `{"version":2}`, "")
				f.call(3-author, decisionOp, acceptInput, "STATE_CHANGED")
				f.assert(`SELECT state='cancelled' FROM bookings WHERE id=$1`, b.ID)
				f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, p.hold)
			})
		}
	}
}

func TestT16OutcomeAndReview(t *testing.T) {
	for _, custom := range []bool{true, false} {
		t.Run(fmt.Sprintf("custom=%t", custom), func(t *testing.T) {
			f := setup(t)
			b := f.source(custom)
			f.target("booking", b.ID)
			const write = "put_bookings_booking_review"
			const reply = "put_bookings_booking_reply"
			const done = `{"version":1,"outcome":"done"}`
			f.call(2, write, `{"stars":2}`, "STATE_CHANGED")
			f.call(1, outcomeOp, done, "STATE_CHANGED")
			f.now = b.End
			f.call(2, outcomeOp, done, "NOT_FOUND")
			f.call(1, outcomeOp, done, "")
			f.call(1, write, `{"stars":2}`, "NOT_FOUND")
			f.call(2, write, `{"stars":2}`, "")
			f.call(2, write, `{"stars":1,"body":"متن"}`, "")
			f.call(1, reply, `{"body":"پاسخ"}`, "VERSION_CHANGED")
			f.Version = 2
			f.call(1, reply, `{"body":"پاسخ"}`, "")
			f.call(1, "post_bookings_booking_report", `{"reason":"گزارش"}`, "")
			f.assert(`SELECT count(*)=1 FROM reviews WHERE booking_id=$1 AND stars=1 AND reported AND NOT hidden`, b.ID)
			f.call(2, "delete_bookings_booking_review", "", "")
			f.assert(`SELECT count(*)=0 FROM reviews WHERE booking_id=$1`, b.ID)
		})
	}
}

func TestT15T19Grace(t *testing.T) {
	f := setup(t)
	f.now = instant("2027-01-20T23:59:59Z")
	body := `{"bid":1,"sid":1,"service":1,"version":1,"start":"2027-01-21T10:00:00Z"}`
	b := f.call(2, "post_bookings", body, "").(booking)
	f.now = f.now.Add(time.Second)
	f.call(2, "post_bookings", body, "PAGE_UNAVAILABLE")
	f.call(2, "post_requests", submitInput, "PAGE_UNAVAILABLE")
	f.call(0, "get_pages_slug_slots", "", "NOT_FOUND")
	f.target("booking", b.ID)
	f.call(2, "get_bookings_booking", "", "")
	p := f.call(2, moveOp, `{"version":1,"start":"2027-01-21T08:00:00Z"}`, "").(proposal)
	f.target("proposal", p.ID)
	f.call(1, decisionOp, acceptInput, "")
	f.call(2, cancelOp, `{"version":2}`, "")
}

func TestT24Atomicity(t *testing.T) {
	f := setup(t)
	id := uuid.NewString()
	// Deliberately reuse a UUID on the second outbox insert, after the
	// occupancy, booking and first outbox row have already been written.
	f.ID = func() string { return id }
	f.call(2, "post_bookings", reserveInput, "23505")
	f.assert(`SELECT count(*)=0 FROM outbox WHERE id=$1`, id)
	f.assert(`SELECT count(*)=0 FROM slots WHERE bid=1 AND sid=1 AND lower(span)='2027-01-03T10:00:00Z'`)
	f.ID = uuid.NewString
	b := f.source(false)
	f.target("booking", b.ID)
	p := f.call(1, moveOp, moveInput, "").(proposal)
	f.target("proposal", p.ID)
	f.ID = func() string { return id }
	f.call(2, decisionOp, acceptInput, "23505")
	f.assert(`SELECT kind='booked' FROM slots WHERE id=$1`, b.slotID)
	f.assert(`SELECT kind='hold' FROM slots WHERE id=$1`, p.hold)
	f.assert(`SELECT state='open' FROM proposals WHERE id=$1`, p.ID)
}

func TestRequestEnds(t *testing.T) {
	f := setup(t)
	r := f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	f.call(1, "post_requests_request_decline", `{"reason":"پذیرش نداریم"}`, "")
	f.call(1, quoteOp, quoteInput, "STATE_CHANGED")
	r = f.call(2, "post_requests", submitInput, "").(request)
	f.target("request", r.ID)
	p := f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	f.call(1, decisionOp, `{"action":"withdraw"}`, "")
	p = f.call(1, quoteOp, quoteInput, "").(proposal)
	f.target("proposal", p.ID)
	f.call(2, "post_requests_request_withdraw", "", "")
	f.call(2, decisionOp, acceptInput, "STATE_CHANGED")
	f.assert(`SELECT kind='released' FROM slots WHERE id=$1`, p.hold)
}

func TestSchedule(t *testing.T) {
	f := setup(t)
	const op = "put_owner_bid_schedule"
	hours := f.call(1, "get_owner_bid_schedule", "", "").(schedule)
	if len(hours.Weekly) != 6 || hours.Weekly[0].Day != "sat" || len(hours.Exceptions) != 1 {
		t.Fatal(hours)
	}
	f.call(1, op, `{"sid":1,"version":1,"weekly":[],"exceptions":[]}`, "SCHEDULE_CONFLICT")
	f.call(1, op, `{"sid":3,"version":1,"weekly":[],"exceptions":[]}`, "FORBIDDEN")
	f.call(1, op, `{"sid":1,"version":1,"weekly":[{"day":"sat","windows":["12:00-14:00","13:15-15:00"]}],"exceptions":[]}`, "FIELD_INVALID")
	const input = `{"sid":1,"version":1,"weekly":[{"day":"sun","windows":["13:00-17:00","09:00-12:00"]}],"exceptions":[{"day":"2027-01-04","windows":["12:00-17:00"]},{"day":"2027-01-05","windows":[]}]}`
	f.call(1, op, input, "")
	f.call(1, op, input, "VERSION_CHANGED")
	hours = f.call(1, "get_owner_bid_schedule", "", "").(schedule)
	if len(hours.Weekly) != 1 || hours.Weekly[0].Windows[0] != "09:00-12:00" || hours.Version != 2 || len(hours.Exceptions) != 2 {
		t.Fatal(hours)
	}
	f.call(2, "post_bookings", reserveInput, "")
	f.assert("SELECT count(*)=6 FROM hours WHERE bid=1 AND sid=3")
}

func TestFormRevision(t *testing.T) {
	f := setup(t)
	r := f.call(2, "post_requests", submitInput, "").(request)
	const op = "put_owner_bid_form"
	f.call(1, op, `{"version":1,"questions":[{"key":"a","kind":"choice","label":"نوع","choices":[""]}],"active":true}`, "FIELD_INVALID")
	const input = `{"version":1,"questions":[{"key":"size","kind":"number","label":"اندازه","required":true,"maximum":12}],"active":true}`
	f.call(1, op, input, "")
	f.call(1, op, input, "VERSION_CHANGED")
	f.call(2, "post_requests", submitInput, "VERSION_CHANGED")
	for _, op := range []string{"get_owner_bid_form", "get_admin_businesses_bid_form"} {
		if f.call(1, op, "", "").(form).Version != 2 {
			t.Fatal(op)
		}
	}
	f.target("request", r.ID)
	original := f.call(1, "get_requests_request", "", "").(request)
	if string(original.Questions) != string(r.Questions) {
		t.Fatal("form overwritten")
	}
	f.Params["bid"] = "2"
	f.Version = 0
	f.call(3, op, `{"version":0,"questions":[{"key":"x","kind":"text","label":"طرح","required":true}],"active":true}`, "")
}
