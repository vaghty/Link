package media

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type store interface {
	put(ctx context.Context, bucket, key, mime string, data []byte) error
	get(ctx context.Context, bucket, key string) ([]byte, error)
}

type database interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

type endpoints struct {
	db      database
	now     func() time.Time
	objects store
	origin  string
}

func Mount(r chi.Router, pool *pgxpool.Pool, now func() time.Time) {
	if now == nil {
		now = time.Now
	}
	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "http://localhost:3000"
	}
	h := endpoints{pool, now, objectStore(), strings.TrimSuffix(origin, "/")}
	h.mount(r)
}

func (h endpoints) mount(r chi.Router) {
	r.Put("/v1/files/{id}", h.upload)
	r.Get("/v1/files/{id}", h.download)
}

func prepare(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil || len(id) != 36 {
		w.WriteHeader(http.StatusNotFound)
		return "", "", false
	}
	session := ""
	if cookie, err := r.Cookie(core.CookieName(os.Getenv("APP_ORIGIN"), "link_session")); err == nil && len(cookie.Value) == 36 && uuid.Validate(cookie.Value) == nil {
		session = cookie.Value
	}
	return id, session, true
}

func lookupFailed(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusServiceUnavailable)
}

func (h endpoints) upload(w http.ResponseWriter, r *http.Request) {
	id, session, ok := prepare(w, r)
	if !ok {
		return
	}
	if session == "" || r.Header.Get("Sec-Fetch-Site") == "cross-site" ||
		(r.Header.Get("Origin") != h.origin && (r.Header.Get("Origin") != "" || strings.HasPrefix(h.origin, "https://"))) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	ctx := r.Context()
	var f file
	err := h.db.QueryRow(ctx, `SELECT m.kind,b.mime,b.size FROM media m JOIN blobs b ON b.media_id=m.id
        JOIN sessions s ON s.id=$2 AND s.actor=m.uploader AND NOT s.admin WHERE m.id=$1 AND NOT m.ready
        AND s.revoked_at IS NULL AND s.expires>$3 AND b.expires>$3 AND m.object_key LIKE 'pending/%'`,
		id, session, h.now()).Scan(&f.kind, &f.mime, &f.size)
	if err != nil {
		lookupFailed(w, err)
		return
	}
	if f.size < 1 || f.size > maxBytes || r.Header.Get("Content-Type") != f.mime {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, int64(f.size)))
	if err != nil || len(raw) != f.size {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	f.content, err = scrub(raw, f.mime)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	// Network I/O happens before acquiring any write lock. Independent keys
	// prevent a losing concurrent PUT from changing the winner's content.
	f.key = "pg/" + id
	if h.objects != nil {
		key := f.objectKey(uuid.NewString())
		if err := h.objects.put(ctx, f.bucket(), key, f.mime, f.content); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		f.key = "minio/" + key
		f.content = nil
	}
	tag, err := h.db.Exec(ctx, `WITH uploaded AS (
        UPDATE media m SET object_key=$1 FROM sessions s,blobs b
        WHERE m.id=$2 AND m.object_key LIKE 'pending/%' AND NOT m.ready
        AND s.id=$3 AND m.uploader=s.actor AND s.revoked_at IS NULL AND s.expires>$4
        AND b.media_id=m.id AND b.expires>$4 RETURNING m.id
    ) UPDATE blobs SET content=$5 WHERE media_id IN (SELECT id FROM uploaded)`, f.key, id, session, h.now(), f.content)
	if err != nil {
		lookupFailed(w, err)
		return
	}
	if tag.RowsAffected() != 1 {
		w.WriteHeader(http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const publicFile = `SELECT m.kind,m.object_key,b.mime,b.content FROM media m JOIN blobs b ON b.media_id=m.id
    JOIN businesses x ON x.id=m.bid WHERE m.id=$1 AND m.ready AND x.published AND NOT x.suspended
    AND EXISTS(SELECT 1 FROM grants g WHERE g.bid=x.id AND g.starts<=$2 AND g.ends+interval '168 hours'>$2)
    AND ((m.kind='post' AND EXISTS(SELECT 1 FROM posts p WHERE p.bid=m.bid AND p.image=m.id AND p.visible AND NOT p.deleted))
    OR (m.kind='avatar' AND x.avatar=m.id)
    OR (m.kind='service' AND EXISTS(SELECT 1 FROM services s WHERE s.bid=m.bid AND s.image=m.id AND s.active)))`

const signedFile = `SELECT m.kind,m.object_key,b.mime,b.content FROM links l
    JOIN sessions session ON session.id=l.session_id AND NOT session.admin JOIN media m ON m.id=l.media_id JOIN blobs b ON b.media_id=m.id
    WHERE l.id=$1 AND m.ready AND l.expires>$2 AND session.id=$3
    AND session.expires>$2 AND session.revoked_at IS NULL AND ` + access

func (h endpoints) download(w http.ResponseWriter, r *http.Request) {
	id, session, ok := prepare(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var f file
	query := publicFile
	args := []any{id, h.now()}
	if session != "" {
		query += " UNION ALL " + signedFile
		args = append(args, session)
	}
	err := h.db.QueryRow(ctx, query, args...).Scan(&f.kind, &f.key, &f.mime, &f.content)
	if err != nil {
		lookupFailed(w, err)
		return
	}
	if strings.HasPrefix(f.key, "minio/") {
		if h.objects == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		f.content, err = h.objects.get(ctx, f.bucket(), strings.TrimPrefix(f.key, "minio/"))
	}
	if err != nil || len(f.content) == 0 || len(f.content) > maxStored || http.DetectContentType(f.content) != f.mime {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", f.mime)
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	_, _ = w.Write(f.content)
}
