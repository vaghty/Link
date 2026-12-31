package telemetry

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

func TestMetricsAndPrivateInput(t *testing.T) {
	t.Setenv("LINK_MODE", "synthetic")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	pool := testdb.New(t)
	r := chi.NewRouter()
	shutdown := Mount(r, pool)
	defer shutdown()
	input := `{"event":"00000000-0000-4000-8000-000000000007","name":"landing_view","device":"mobile"}`
	sample := func(body string, want int) {
		req := httptest.NewRequest("POST", "/v1/events", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("status %d want %d", w.Code, want)
		}
	}
	sample(input, 204)
	sample(input, 204)
	sample(strings.Replace(input, "landing_view", "grant_created", 1), 422)
	sample(strings.Replace(input, `"device"`, `"phone"`, 1), 422)
	sample(strings.Replace(input, "mobile", "other_person", 1), 422)
	Record("post_bookings", 409, time.Now())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	body := w.Body.String()
	if w.Code != 200 {
		t.Fatalf("bad metrics response %d", w.Code)
	}
	for _, want := range []string{
		"link_metrics_db_up 1",
		`link_http_requests_total{route="post_bookings",status="409"}`,
		`link_product_events_total{category="other",event="landing_view",source="synthetic_client"} 1`,
		`link_product_events_total{category="salon",event="booking_confirmed",source="synthetic_server"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing metric %s", want)
		}
	}
	for _, blocked := range []string{"other_person", "test:owner", "00000000-0000-4000", "استودیو آوا"} {
		if strings.Contains(body, blocked) {
			t.Error("sensitive dimension leaked")
		}
	}
}

func TestTraceContext(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	defer Tracing()()
	ctx, id, finish := Start(context.Background(), "post_bookings")
	defer finish()
	parent := TraceParent(ctx)
	if len(id) != 32 || !strings.Contains(parent, id) {
		t.Fatal("missing parent")
	}
	_, end := Consume(ctx, "booking.confirmed", parent)
	end()
}
