package telemetry

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type browserEvent struct {
	Event    string `json:"event"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Device   string `json:"device"`
}

func (e browserEvent) valid() bool {
	if len(e.Event) != 36 || uuid.Validate(e.Event) != nil {
		return false
	}
	return slices.Contains([]string{"landing_view", "setup_started", "profile_view", "service_selected", "otp_started"}, e.Name) &&
		slices.Contains([]string{"salon", "tattoo", "barber", "other"}, e.Category) &&
		slices.Contains([]string{"mobile", "desktop", "other"}, e.Device)
}

func ingest(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := http.StatusNoContent
		start := time.Now()
		defer func() { Record("post_events", status, start); w.WriteHeader(status) }()
		w.Header().Set("Cache-Control", "no-store")
		if os.Getenv("LINK_MODE") != "synthetic" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			status = http.StatusForbidden
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" {
			status = http.StatusUnsupportedMediaType
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
		if err != nil {
			status = http.StatusRequestEntityTooLarge
			return
		}
		event := browserEvent{Category: "other", Device: "other"}
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if !json.Valid(body) || decoder.Decode(&event) != nil || !event.valid() {
			status = http.StatusUnprocessableEntity
			return
		}
		// Replay protection applies across replicas. A new payload cannot
		// overwrite a previously accepted event or claim to be server data.
		_, err = pool.Exec(r.Context(), `INSERT INTO product_events(event,name,category,device,source,at)
            VALUES ($1,$2,$3,$4,'synthetic_client',$5) ON CONFLICT(event) DO NOTHING`,
			event.Event, event.Name, event.Category, event.Device, clock())
		if err != nil {
			status = http.StatusServiceUnavailable
		}
	}
}

func clock() time.Time {
	if fixed, err := time.Parse(time.RFC3339, os.Getenv("LINK_NOW")); err == nil {
		return fixed.UTC()
	}
	return time.Now().UTC()
}
