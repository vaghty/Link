package billing

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Callback only schedules a server check. Even the order ID for the return
// URL comes from our database, never from a browser-supplied target.
func Callback(pool *pgxpool.Pool, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		gateway := chi.URLParam(r, "gateway")
		q := r.URL.Query()
		var tokenKey, statusKey string
		switch gateway {
		case "vandar":
			tokenKey, statusKey = "token", "payment_status"
		case "zarinpal":
			tokenKey, statusKey = "Authority", "Status"
		}
		token, status := q.Get(tokenKey), q.Get(statusKey)
		if !authority.MatchString(token) || len(q[tokenKey]) != 1 || len(q[statusKey]) > 1 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		state := "checking"
		if status == "OK" {
			state = "verify"
		}
		ctx := r.Context()
		var orderID string
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			err := tx.QueryRow(ctx, `SELECT o.id::text FROM orders o JOIN attempts a ON a.order_id=o.id
                WHERE a.gateway=$1 AND a.provider_id=$2 FOR UPDATE OF o`, gateway, token).Scan(&orderID)
			if err != nil {
				return err
			}
			// Fence an in-flight background inquiry so a return cannot be lost.
			tag, err := tx.Exec(ctx, `UPDATE attempts SET next_check=$3,state=$4,updated_at=$3,lease_id=NULL,lease_until=NULL
                WHERE gateway=$1 AND provider_id=$2 AND state='pending'`, gateway, token, now(), state)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			_, err = tx.Exec(ctx, "UPDATE orders SET status='checking' WHERE id=$1 AND status='pending'", orderID)
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		http.Redirect(w, r, "/owner/orders/"+orderID, http.StatusSeeOther)
	}
}
