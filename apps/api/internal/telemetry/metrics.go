package telemetry

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "link_http_requests_total", Help: "HTTP responses by operation ID and status."}, []string{"route", "status"})
	latency  = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "link_http_duration_seconds", Help: "HTTP handler duration.", Buckets: []float64{.005, .01, .025, .05, .1, .2, .35, .5, .7, 1, 2.5, 5, 10}}, []string{"route"})
)

// Record accepts the compiled operation ID, never the path or a query string.
func Record(route string, status int, start time.Time) {
	requests.WithLabelValues(route, strconv.Itoa(status)).Inc()
	latency.WithLabelValues(route).Observe(time.Since(start).Seconds())
}

func Mount(r chi.Router, pool *pgxpool.Pool) func() {
	registry := prometheus.NewRegistry()
	registry.MustRegister(requests, latency, collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	registry.MustRegister(databaseStats{pool})
	r.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{MaxRequestsInFlight: 1, Timeout: 4 * time.Second}))
	r.Post("/v1/events", ingest(pool))
	return Tracing()
}

type databaseStats struct{ pool *pgxpool.Pool }

func (databaseStats) Describe(chan<- *prometheus.Desc) {}

func (d databaseStats) Collect(out chan<- prometheus.Metric) {
	gauge := func(name, help string, value float64, labels ...string) {
		desc := prometheus.NewDesc("link_"+name, help, nil, labelsMap(labels))
		out <- prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, value)
	}
	s := d.pool.Stat()
	gauge("db_connections", "PostgreSQL pool connections.", float64(s.AcquiredConns()), "state", "acquired")
	gauge("db_connections", "PostgreSQL pool connections.", float64(s.IdleConns()), "state", "idle")
	gauge("db_connections", "PostgreSQL pool connections.", float64(s.MaxConns()), "state", "limit")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rows, err := d.pool.Query(ctx, totals, clock())
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var key, label, second, source string
			var n float64
			if err = rows.Scan(&key, &label, &second, &source, &n); err != nil {
				break
			}
			switch key {
			case "orders":
				gauge(key, "Order snapshot by state.", n, "state", label)
			case "queue_depth":
				gauge(key, "Due unfinished events.", n)
			case "queue_age_seconds":
				gauge(key, "Age of oldest due event.", n)
			case "lock_waiters":
				gauge(key, "Database lock waiters.", n)
			case "deliveries":
				gauge(key, "Delivery snapshot by channel and state.", n, "channel", label, "state", second)
			case "grants_total":
				gauge(key, "Committed subscription grants.", n)
			case "events":
				gauge("product_events_total", "Deduplicated synthetic event count in current dataset.", n, "event", label, "category", second, "source", source)
			}
		}
		if err == nil {
			err = rows.Err()
		}
	}
	if err != nil {
		slog.Warn("metrics snapshot unavailable")
		gauge("metrics_db_up", "Successful database scrape.", 0)
		return
	}
	gauge("metrics_db_up", "Successful database scrape.", 1)
}

func labelsMap(pairs []string) prometheus.Labels {
	labels := prometheus.Labels{}
	for i := 0; i < len(pairs); i += 2 {
		labels[pairs[i]] = pairs[i+1]
	}
	return labels
}

// Shared snapshots must be aggregated with max across API replicas. SQL
// projects only finite dimensions and counts. Business names are never labels.
// Count a durable booking once even though it has two outbox recipients.
const totals = `
WITH pending AS (
    SELECT due FROM outbox WHERE done_at IS NULL AND due<=$1
), business AS (
    SELECT id,CASE WHEN category IN ('salon','barber','tattoo') THEN category ELSE 'other' END AS category FROM businesses
), facts AS (
    SELECT 'draft_created' AS name,id AS bid FROM businesses
    UNION ALL SELECT 'page_published',id FROM businesses WHERE published
    UNION ALL SELECT 'request_sent',bid FROM requests
    UNION ALL SELECT 'proposal_sent',bid FROM proposals
    UNION ALL SELECT 'proposal_'||state,bid FROM proposals WHERE state IN ('accepted','rejected','expired')
    UNION ALL SELECT 'booking_confirmed',bid FROM bookings
    UNION ALL SELECT 'booking_'||state,bid FROM bookings WHERE state IN ('cancelled','done','absent')
    UNION ALL SELECT 'booking_moved',b.bid FROM audit a JOIN bookings b ON a.target='booking:'||b.id::text
        WHERE a.delta->'change'->>'event'='moved'
    UNION ALL SELECT 'checkout_started',bid FROM orders
    UNION ALL SELECT 'grant_created',bid FROM grants
    UNION ALL SELECT 'renewed',g.bid FROM grants g WHERE EXISTS (SELECT 1 FROM grants p WHERE p.bid=g.bid AND p.ends<=g.starts)
)
SELECT 'queue_depth' AS key,'' AS label,'' AS second,'' AS source,count(*)::float8 AS n FROM pending
UNION ALL SELECT 'queue_age_seconds','','','',coalesce(extract(epoch FROM $1::timestamptz-min(due)),0) FROM pending
UNION ALL SELECT 'lock_waiters','','','',count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'
UNION ALL SELECT 'orders',status,'','',count(*) FROM orders GROUP BY status
UNION ALL SELECT 'deliveries',channel,state,'',count(*) FROM deliveries
    WHERE channel IN ('sms','push','inbox') AND state IN ('sent','skipped','queued','sending','delivered','failed','unknown','accepted','retryable')
    GROUP BY channel,state
UNION ALL SELECT 'grants_total','','','',count(*) FROM grants
UNION ALL SELECT 'events',name,category,'synthetic_server',count(*) FROM facts JOIN business ON bid=business.id GROUP BY name,category
UNION ALL SELECT 'events','otp_verified','other','synthetic_server',count(*) FROM challenges WHERE used
UNION ALL SELECT 'events',name,category,'synthetic_client',count(*) FROM product_events WHERE source='synthetic_client'
    AND name IN ('landing_view','setup_started','profile_view','service_selected','otp_started')
    AND category IN ('salon','barber','tattoo','other') GROUP BY name,category`
