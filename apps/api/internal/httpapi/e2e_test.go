package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaghty/Link/apps/api/internal/media"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

type fixture struct {
	t       *testing.T
	pool    *pgxpool.Pool
	urls    []string
	clients map[int]*http.Client
	now     time.Time
	table   map[string]route
}

func setup(t *testing.T) *fixture {
	f := &fixture{t: t, pool: testdb.New(t), clients: map[int]*http.Client{}, now: time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC)}
	if err := json.Unmarshal(routes, &f.table); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		api := Server{Pool: f.pool, Now: func() time.Time { return f.now }, Origin: "http://localhost:3000", Handlers: Modules()}
		r := api.Router()
		media.Mount(r, f.pool, api.Now)
		s := httptest.NewServer(r)
		t.Cleanup(s.Close)
		f.urls = append(f.urls, s.URL)
	}
	for i := 0; i <= 12; i++ {
		jar, _ := cookiejar.New(nil)
		f.clients[i] = &http.Client{Jar: jar, Timeout: 10 * time.Second}
	}
	return f
}
func (f *fixture) request(replica, actor int, op, path, body, key string, version int) (int, []byte) {
	req, err := http.NewRequest(f.table[op].Method, f.urls[replica]+"/v1"+path, strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Change-Reason", "بررسی")
	req.Header.Set("If-Match", fmt.Sprint(version))
	req.Header.Set("Idempotency-Key", key)
	res, err := f.clients[actor].Do(req)
	if err != nil {
		f.t.Error(err)
		return 0, nil
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		f.t.Error(err)
	}
	return res.StatusCode, data
}
func (f *fixture) call(actor int, op, path, body string, ver ...int) string {
	f.t.Helper()
	d, ok := f.table[op]
	if !ok {
		f.t.Fatal(op)
	}
	version := 1
	if len(ver) > 0 {
		version = ver[0]
	}
	status, b := f.request(0, actor, op, path, body, uuid.NewString(), version)
	if status != 200 {
		f.t.Fatalf("%s expected success got %d %s", op, status, b)
	}
	f.t.Log("success", op)
	if d.Role != "public" {
		status, bad := f.request(1, 0, op, path, body, uuid.NewString(), version)
		if status != 401 || !bytes.Contains(bad, []byte("LOGIN_REQUIRED")) {
			f.t.Fatalf("%s expected 401 got %d", op, status)
		}
		f.t.Log("error", op)
	}
	return string(b)
}
func field(body, name string) string {
	var v map[string]any
	if e := json.Unmarshal([]byte(body), &v); e != nil {
		panic(e)
	}
	return fmt.Sprint(v[name])
}
func (f *fixture) login(n int) {
	b := f.call(n, "post_otp", "/otp", fmt.Sprintf(`{"mobile":"0900000%04d"}`, n))
	f.call(n, "post_verify", "/verify", fmt.Sprintf(`{"challenge":"%s","code":"12345"}`, field(b, "challenge")))
}
func (f *fixture) exec(query string) {
	if _, e := f.pool.Exec(context.Background(), query); e != nil {
		f.t.Fatal(e)
	}
}

const reserve = `{"bid":1,"service":1,"sid":1,"version":1,"start":"2027-01-06T09:00:00Z"}`

func TestT05T06T17T25HTTPRace(t *testing.T) {
	f := setup(t)
	type result struct {
		status, actor int
		key, receipt  string
	}
	done := make(chan result, 8)
	start := make(chan struct{})
	for i := 2; i <= 9; i++ {
		f.login(i)
	}
	for actor := 2; actor <= 9; actor++ {
		go func() {
			<-start
			key := uuid.NewString()
			s, b := f.request(actor%2, actor, "post_bookings", "/bookings", reserve, key, 1)
			done <- result{s, actor, key, string(b)}
		}()
	}
	close(start)
	winners := 0
	for range 8 {
		r := <-done
		switch r.status {
		case 200:
			winners++
			status, b := f.request(1-r.actor%2, r.actor, "post_bookings", "/bookings", reserve, r.key, 1)
			if status != 200 || field(string(b), "booking") != field(r.receipt, "booking") {
				t.Fatal("receipt replay")
			}
			if s, _ := f.request(1, r.actor, "post_bookings", "/bookings", strings.Replace(reserve, "09:00", "10:00", 1), r.key, 1); s != 409 {
				t.Fatal("key reuse", s)
			}
		case 409:
			if field(r.receipt, "code") != "SLOT_TAKEN" {
				t.Fatal("unexpected conflict", r.receipt)
			}
		default:
			t.Fatal(r.status, r.receipt)
		}
	}
	var count int
	if err := f.pool.QueryRow(t.Context(), "select count(*) from bookings where id>=100").Scan(&count); err != nil || count != 1 || winners != 1 {
		t.Fatal(err, count, winners)
	}
	t.Log("two HTTP servers, eight attempts, one booking, seven conflicts, cross-server replay")
}
func TestHTTPContract(t *testing.T) {
	f := setup(t)
	for i := 1; i <= 5; i++ {
		f.login(i)
	}
	call := f.call
	for _, op := range []string{"post_otp", "post_verify", "get_pages_slug", "get_pages_slug_reviews", "get_pages_slug_posts", "get_pages_slug_slots", "get_tariffs"} {
		path := strings.Replace(f.table[op].Path, "{slug}", "unknown", 1)
		if op == "get_tariffs" {
			path += "?cursor=!"
		}
		status, _ := f.request(1, 0, op, path, "{}", uuid.NewString(), 1)
		if status < 400 || status >= 500 {
			t.Fatal(op, status)
		}
		t.Log("error", op)
	}
	call(0, "get_pages_slug", "/pages/ava", "")
	call(0, "get_pages_slug_posts", "/pages/ava/posts", "")
	call(0, "get_pages_slug_reviews", "/pages/ava/reviews", "")
	call(0, "get_pages_slug_slots", "/pages/ava/slots?day=2027-01-06&sid=1&service=1", "")
	call(0, "get_tariffs", "/tariffs", "")
	call(3, "post_businesses", "/businesses", `{"name":"صفحه من","slug":"new-page","category":"salon"}`)
	call(1, "get_owner_bid", "/owner/1", "")
	call(1, "get_owner_bid_preview", "/owner/1/preview", "")
	call(1, "put_owner_bid_profile", "/owner/1/profile", `{"version":1,"bio":"نمونه"}`)
	call(1, "put_owner_bid_publication", "/owner/1/publication", `{"version":2,"published":true,"calendarOpen":true}`, 2)
	call(1, "get_owner_bid_availability", "/owner/1/availability?minutes=45&day=2027-01-06", "")
	call(2, "get_bookings_booking_availability", "/bookings/1/availability?day=2027-01-06", "")
	hours := call(1, "get_owner_bid_schedule", "/owner/1/schedule", "")
	call(1, "put_owner_bid_schedule", "/owner/1/schedule", hours)
	form := call(1, "get_owner_bid_form", "/owner/1/form", "")
	call(1, "get_owner_bid_services", "/owner/1/services", "")
	svc := `{"title":"خدمت تازه","minutes":45,"rial":5000000,"active":true}`
	call(1, "post_owner_bid_services", "/owner/1/services", svc)
	b := call(2, "post_bookings", "/bookings", reserve)
	booking := "/bookings/" + field(b, "booking")
	call(2, "get_bookings", "/bookings", "")
	call(1, "get_owner_bid_bookings", "/owner/1/bookings?day=2027-01-06", "")
	call(2, "get_bookings_booking", booking, "")
	call(2, "post_bookings_booking_moves", booking+"/moves", `{"version":1,"start":"2027-01-06T11:00:00Z"}`)
	call(1, "post_bookings_booking_cancel", booking+"/cancel", `{"version":1}`)
	call(2, "put_bookings_booking_review", "/bookings/2/review", `{"stars":3,"body":"نظر"}`)
	call(1, "put_bookings_booking_reply", "/bookings/2/reply", `{"body":"سپاس"}`, 2)
	call(1, "post_bookings_booking_report", "/bookings/2/report", `{"reason":"بررسی شود"}`)
	call(4, "get_admin_reports", "/admin/reports", "")
	call(4, "put_admin_reports_booking", "/admin/reports/2", `{"enabled":true,"reason":"مجاز"}`, 4)
	call(2, "delete_bookings_booking_review", "/bookings/2/review", "")
	submit := func() string {
		return "/requests/" + field(call(2, "post_requests", "/requests", `{"bid":1,"sid":1,"formVersion":1,"answers":{"design":"گل"}}`), "request")
	}
	r := submit()
	call(2, "get_requests", "/requests", "")
	call(1, "get_owner_bid_requests", "/owner/1/requests", "")
	call(2, "get_requests_request", r, "")
	call(1, "post_requests_request_decline", r+"/decline", `{"reason":"مشغول"}`)
	call(2, "post_requests_request_withdraw", submit()+"/withdraw", "")
	p := call(1, "post_requests_request_quotes", submit()+"/quotes", `{"title":"طرح","minutes":45,"start":"2027-01-06T12:00:00Z","rial":5000000}`)
	path := "/proposals/" + field(p, "proposal")
	call(2, "get_proposals_proposal", path, "")
	call(2, "post_proposals_proposal_decision", path+"/decision", `{"action":"accept"}`)
	call(1, "put_owner_bid_form", "/owner/1/form", form)
	call(1, "put_owner_bid_services_service", "/owner/1/services/1", svc)
	f.media()
	call(1, "get_owner_bid_subscription", "/owner/1/subscription", "")
	f.exec("update orders set status='failed' where status='checking'")
	order := call(1, "post_orders", "/orders", `{"bid":1,"version":1,"term":"month","gateway":"vandar"}`)
	path = "/orders/" + field(order, "order")
	call(1, "get_orders_order", path, "")
	call(1, "post_orders_order_check", path+"/check", "")
	call(4, "post_admin_orders_order_check", "/admin"+path+"/check", `{"reason":"پیگیری"}`)
	call(4, "get_admin_orders", "/admin/orders", "")
	call(4, "put_admin_prices_term", "/admin/prices/month", `{"version":1,"rial":9000000,"reason":"اصلاح"}`)
	call(4, "get_admin_businesses", "/admin/businesses", "")
	call(4, "get_admin_services", "/admin/services", "")
	call(4, "put_admin_businesses_bid_profile", "/admin/businesses/1/profile", `{"version":3,"bio":"تازه"}`, 3)
	call(4, "put_admin_businesses_bid_services_service", "/admin/businesses/1/services/1", svc, 2)
	call(4, "get_admin_businesses_bid_form", "/admin/businesses/1/form", "")
	call(4, "put_admin_businesses_bid", "/admin/businesses/1", `{"enabled":true,"reason":"مجاز"}`, 4)
	call(4, "get_admin_rules", "/admin/rules", "")
	call(4, "post_admin_rules_test", "/admin/rules/test", `{"sample":"کارگاه","text":"کار","mode":"word"}`)
	rule := call(4, "post_admin_rules", "/admin/rules", `{"text":"کار","mode":"sequence","active":true}`)
	if status, _ := f.request(1, 1, "post_owner_bid_services", "/owner/1/services", strings.Replace(svc, "خدمت تازه", "كـارگاه", 1), uuid.NewString(), 1); status != 422 {
		t.Fatal("T22", status)
	}
	call(4, "put_admin_rules_rule", "/admin/rules/"+field(rule, "rule"), `{"text":"کار","mode":"word","active":true}`)
	call(4, "get_admin_audit", "/admin/audit", "")
	var events []struct{ Event string }
	if err := json.Unmarshal([]byte(call(2, "get_notifications", "/notifications", "")), &events); err != nil {
		t.Fatal(err)
	}
	call(2, "post_notifications_event_seen", "/notifications/"+events[0].Event+"/seen", "")
	path = "/devices/" + uuid.NewString()
	call(2, "put_devices_device", path, `{"token":"synthetic"}`)
	call(2, "delete_devices_device", path, "")
	f.now = f.now.Add(6 * time.Hour)
	call(1, "post_bookings_booking_outcome", "/bookings/1/outcome", `{"version":1,"outcome":"done"}`)
	call(2, "delete_session", "/session", "")
}
func (f *fixture) media() {
	f.t.Helper()
	var buf bytes.Buffer
	if e := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 64, 64))); e != nil {
		f.t.Fatal(e)
	}
	id := field(f.call(1, "post_media", "/media", fmt.Sprintf(`{"bid":1,"kind":"post","mime":"image/png","bytes":%d}`, buf.Len())), "media")
	req, _ := http.NewRequest("PUT", f.urls[0]+"/v1/files/"+id, &buf)
	req.Header.Set("Content-Type", "image/png")
	res, err := f.clients[1].Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 204 {
		f.t.Fatal(res.StatusCode)
	}
	f.call(1, "post_media_media_finish", "/media/"+id+"/finish", "")
	f.call(1, "get_media_media", "/media/"+id, "")
	f.call(1, "get_owner_bid_posts", "/owner/1/posts", "")
	body := fmt.Sprintf(`{"image":"%s","visible":true}`, id)
	path := "/owner/1/posts/" + field(f.call(1, "post_owner_bid_posts", "/owner/1/posts", body), "post")
	f.call(1, "put_owner_bid_posts_post", path, body)
	f.call(1, "delete_owner_bid_posts_post", path, "")
}

func TestT01T02T04T14T22T27(t *testing.T) {
	f := setup(t)
	for i := 1; i <= 5; i++ {
		f.login(i)
	}
	denied := func(actor int, op, path, body string, want int) {
		t.Helper()
		status, _ := f.request(1, actor, op, path, body, uuid.NewString(), 1)
		if status != want {
			t.Fatalf("%s got %d want %d", op, status, want)
		}
	}
	var n int
	if err := f.pool.QueryRow(t.Context(), "select count(*) from bookings where id>=100").Scan(&n); err != nil || n != 0 {
		t.Fatal("verification created a booking")
	}
	body := `{"name":"استودیو نمونه","slug":"single-winner","category":"tattoo"}`
	done := make(chan int, 2)
	for i := range 2 {
		go func() {
			s, _ := f.request(i, 1+2*i, "post_businesses", "/businesses", body, uuid.NewString(), 1)
			done <- s
		}()
	}
	a, b := <-done, <-done
	if a+b != 609 || (a != 200 && b != 200) {
		t.Fatal(a, b)
	}
	denied(0, "get_pages_slug", "/pages/single-winner", "", 404)
	denied(3, "get_requests_request", "/requests/1", "", 404)
	denied(3, "get_owner_bid_preview", "/owner/1/preview", "", 404)
	denied(5, "put_admin_businesses_bid", "/admin/businesses/1", `{"enabled":false,"reason":"آزمایش"}`, 403)
	denied(5, "get_admin_audit", "/admin/audit", "", 403)
	denied(2, "get_admin_businesses", "/admin/businesses", "", 403)
	f.call(5, "get_admin_businesses", "/admin/businesses", "")
	f.call(1, "delete_session", "/session", "")
	denied(1, "get_owner_bid", "/owner/1", "", 401)
}
