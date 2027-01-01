package billing

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

type fixture struct {
	Worker
	now time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := testdb.New(t)
	f := &fixture{now: instant("2027-01-03T08:00:00Z")}
	f.Worker = Worker{Pool: pool, Now: func() time.Time { return f.now }, Gateways: SyntheticGateways()}
	// Resolve the deliberately unresolved seed order in the private schema.
	f.exec(t, "UPDATE orders SET status='failed' WHERE status='checking'; UPDATE attempts SET state='failed' WHERE state='checking'")
	return f
}

func (f *fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.Pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) call(op string, actor int64, params map[string]string, body string) (any, error) {
	ctx := context.Background()
	var response any
	err := pgx.BeginFunc(ctx, f.Pool, func(tx pgx.Tx) error {
		var err error
		response, err = Handlers()[op](ctx, &core.Call{Tx: tx, Actor: actor, Params: params, Op: op, Body: []byte(body), Version: 1, ID: uuid.NewString, Now: f.Now})
		return err
	})
	return response, err
}
func (f *fixture) must(t *testing.T, op string, actor int64, params map[string]string, body string) any {
	t.Helper()
	response, err := f.call(op, actor, params, body)
	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
	return response
}
func (f *fixture) run(t *testing.T) {
	t.Helper()
	if worked, err := f.RunOnce(context.Background()); !worked || err != nil {
		t.Fatalf("worker did work=%v: %v", worked, err)
	}
}
func (f *fixture) checkout(t *testing.T, gateway string) order {
	t.Helper()
	input := fmt.Sprintf(`{"bid":1,"term":"year","version":1,"gateway":%q}`, gateway)
	o := f.must(t, "post_orders", 1, nil, input).(order)
	f.run(t)
	return o
}
func (f *fixture) assertEffects(t *testing.T, o order, state string, grants int) {
	t.Helper()
	var got string
	var receipts, issued, events int
	err := f.Pool.QueryRow(context.Background(), `SELECT status,
        (SELECT count(*) FROM receipts WHERE order_id=o.id),
        (SELECT count(*) FROM grants WHERE order_id=o.id),
        (SELECT count(*) FROM outbox WHERE entity='order:'||o.id::text)
        FROM orders o WHERE o.id=$1`, o.ID).Scan(&got, &receipts, &issued, &events)
	if err != nil || got != state || receipts != grants || issued != grants || events != 3*grants {
		t.Fatalf("state=%s receipts=%d issued=%d events=%d err=%v", got, receipts, issued, events, err)
	}
}

func TestT11PriceSnapshotAndOwnership(t *testing.T) {
	f := newFixture(t)
	params := map[string]string{"term": "year"}
	input := `{"bid":1,"term":"year","version":1,"gateway":"vandar"}`
	if _, err := f.call("post_orders", 2, nil, input); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("owner bypass: %v", err)
	}
	o := f.checkout(t, "vandar")
	id := map[string]string{"order": o.ID}
	if _, err := f.call("get_orders_order", 2, id, ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("private order: %v", err)
	}
	if _, err := f.call("post_orders_order_check", 2, id, ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("private check: %v", err)
	}
	if _, err := f.call("post_orders", 1, nil, input); err == nil || err.Error() != "ORDER_OPEN" {
		t.Fatalf("second payment allowed: %v", err)
	}
	change := `{"version":1,"rial":61000000,"reason":"اصلاح تعرفه"}`
	f.must(t, "put_admin_prices_term", 4, params, change)
	if _, err := f.call("put_admin_prices_term", 4, params, change); err == nil || err.Error() != "VERSION_CHANGED" {
		t.Fatalf("stale revision %v", err)
	}
	prices := f.must(t, "get_tariffs", 0, nil, "").([]tariff)
	if len(prices) != 2 || prices[1].Version != 2 || prices[1].SavingRial != 57800000 {
		t.Fatalf("prices %#v", prices)
	}
	f.must(t, "post_orders_order_check", 1, id, "")
	f.run(t)
	f.assertEffects(t, o, "paid", 1)
	if _, err := f.call("post_orders", 1, nil, input); err == nil || err.Error() != "VERSION_CHANGED" {
		t.Fatalf("stale order %v", err)
	}
	if got := f.must(t, "get_orders_order", 1, id, "").(order); got.Rial != 60000000 || got.Version != 1 {
		t.Fatalf("snapshot changed: %v", got)
	}
	if got := f.must(t, "get_admin_orders", 4, map[string]string{"q": o.ID, "status": "paid"}, "").([]order); len(got) != 1 || got[0].Redirect != "" {
		t.Fatal(got)
	}
	if got := f.must(t, "post_orders", 1, nil, strings.Replace(input, `"version":1`, `"version":2`, 1)).(order); got.Rial != 61000000 {
		t.Fatal(got)
	}
}

func TestT12T23ConcurrentCallbacksAndRecovery(t *testing.T) {
	for _, gateway := range []string{"vandar", "zarinpal"} {
		t.Run(gateway, func(t *testing.T) {
			f := newFixture(t)
			ctx := context.Background()
			o := f.checkout(t, gateway)
			var token string
			if err := f.Pool.QueryRow(ctx, "SELECT provider_id FROM attempts WHERE order_id=$1", o.ID).Scan(&token); err != nil {
				t.Fatal(err)
			}
			query := "?token=" + token + "&payment_status=OK"
			if gateway == "zarinpal" {
				query = "?Authority=" + token + "&Status=OK"
			}
			var servers [2]chi.Router
			for i := range servers {
				servers[i] = chi.NewRouter()
				servers[i].Get("/callbacks/{gateway}", Callback(f.Pool, f.Now))
			}
			var wg sync.WaitGroup
			for i := range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					w := httptest.NewRecorder()
					r := httptest.NewRequest("GET", "/callbacks/"+gateway+query, nil)
					servers[i%2].ServeHTTP(w, r)
					if w.Code != 303 || w.Header().Get("Location") != "/owner/orders/"+o.ID {
						t.Errorf("callback %d %s", w.Code, w.Header().Get("Location"))
					}
				}()
			}
			wg.Wait()
			f.assertEffects(t, o, "checking", 0)
			j, err := f.claim(ctx)
			if err != nil {
				t.Fatal(err)
			}
			first := f.process(ctx, j)
			if first.err != nil || first.proof.Ref == "" {
				t.Fatalf("provider did not verify: %v", first.err)
			}
			// Simulate losing the process and its uncommitted result.
			f.now = f.now.Add(31 * time.Second)
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if _, err := f.RunOnce(ctx); err != nil {
						t.Error(err)
					}
				}()
			}
			wg.Wait()
			if err := f.persist(ctx, j, first); err != nil {
				t.Fatal(err)
			}
			f.assertEffects(t, o, "paid", 1)
			if got := f.must(t, "post_admin_orders_order_check", 4, map[string]string{"order": o.ID}, `{"reason":"بررسی مجدد"}`).(order); got.State != "paid" {
				t.Fatal(got)
			}
			f.assertEffects(t, o, "paid", 1)
		})
	}
}

func TestT12MismatchAndUnknownRecovery(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	o := f.checkout(t, "vandar")
	id := map[string]string{"order": o.ID}
	f.must(t, "post_orders_order_check", 1, id, "")
	for _, delay := range delays {
		j, err := f.claim(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.persist(ctx, j, result{err: ErrUnavailable}); err != nil {
			t.Fatal(err)
		}
		f.assertEffects(t, o, "checking", 0)
		if _, err := f.claim(ctx); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("premature retry: %v", err)
		}
		f.now = f.now.Add(delay)
	}
	j, err := f.claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out := f.process(ctx, j)
	out.proof.Rial += 10
	if err := f.persist(ctx, j, out); err != nil {
		t.Fatal(err)
	}
	f.assertEffects(t, o, "review", 0)
	if got := f.must(t, "post_orders_order_check", 1, id, "").(order); got.State != "review" {
		t.Fatal("review bypassed")
	}
}

func TestT15T19T20GraceAndSuspension(t *testing.T) {
	f := newFixture(t)
	sub := func() subscriptionView {
		return f.must(t, "get_owner_bid_subscription", 1, map[string]string{"bid": "1"}, "").(subscriptionView)
	}
	f.now = instant("2027-01-20T23:59:59Z")
	if sub().Status != "grace" {
		t.Fatal("early expiry")
	}
	f.now = f.now.Add(time.Second)
	if sub().Status != "expired" {
		t.Fatal("late expiry")
	}
	f.exec(t, "UPDATE businesses SET suspended=true WHERE id=1")
	o := f.checkout(t, "zarinpal")
	f.must(t, "post_orders_order_check", 1, map[string]string{"order": o.ID}, "")
	f.run(t)
	f.assertEffects(t, o, "paid", 1)
	s := sub()
	if s.Status != "suspended" || s.End == nil || !s.End.After(f.now) {
		t.Fatal(s)
	}
	var count int
	if err := f.Pool.QueryRow(context.Background(), "SELECT count(*) FROM bookings WHERE id=1 AND state='confirmed'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("old booking changed %v %d", err, count)
	}
}

func TestT23CallbackFencesInFlightInquiry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	o := f.checkout(t, "vandar")
	f.exec(t, "UPDATE attempts SET next_check=$2 WHERE order_id=$1", o.ID, f.now)
	j, err := f.claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	router.Get("/callbacks/{gateway}", Callback(f.Pool, f.Now))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/callbacks/vandar?payment_status=OK&token="+j.ProviderID, nil))
	if response.Code != 303 {
		t.Fatal(response.Code)
	}
	if err = f.persist(ctx, j, result{err: ErrPending}); err != nil {
		t.Fatal(err)
	}
	f.assertEffects(t, o, "checking", 0)
	f.run(t)
	f.assertEffects(t, o, "paid", 1)
}

func TestT12SettlementRollbackAndRetry(t *testing.T) {
	f := newFixture(t)
	o := f.checkout(t, "zarinpal")
	f.must(t, "post_orders_order_check", 1, map[string]string{"order": o.ID}, "")
	f.exec(t, "ALTER TABLE outbox ADD CONSTRAINT reject_extension CHECK(topic <> 'subscription.extended') NOT VALID")
	if worked, err := f.RunOnce(context.Background()); !worked || err == nil {
		t.Fatal("expected outbox failure")
	}
	f.assertEffects(t, o, "checking", 0)
	f.exec(t, "ALTER TABLE outbox DROP CONSTRAINT reject_extension")
	f.now = f.now.Add(31 * time.Second)
	f.run(t)
	f.assertEffects(t, o, "paid", 1)
}

func TestT12RejectedCheckoutAllowsExplicitRetry(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	o := f.checkout(t, "vandar")
	f.must(t, "post_orders_order_check", 1, map[string]string{"order": o.ID}, "")
	j, err := f.claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.persist(ctx, j, result{err: ErrRejected}); err != nil {
		t.Fatal(err)
	}
	f.assertEffects(t, o, "failed", 0)
	retry := f.checkout(t, "zarinpal")
	if retry.ID == o.ID {
		t.Fatal("reused rejected order")
	}
	f.assertEffects(t, retry, "pending", 0)
}
