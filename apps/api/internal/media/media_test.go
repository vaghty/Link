package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

func picture(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatal(err)
	}
	return append(buf.Bytes(), []byte("synthetic-trailer")...)
}

func TestSanitize(t *testing.T) {
	raw := picture(t)
	cleaned, err := scrub(raw, "image/png")
	if err != nil || bytes.Contains(cleaned, []byte("synthetic-trailer")) {
		t.Fatal("did not strip trailer")
	}
	if _, err = scrub(raw, "image/jpeg"); err == nil {
		t.Fatal("mime not checked")
	}
	if _, err = scrub(raw[:16], "image/png"); err == nil {
		t.Fatal("truncated image")
	}
	if _, err = scrub(make([]byte, maxBytes+1), "image/png"); err == nil {
		t.Fatal("too large")
	}
}

type memoryStore map[string][]byte

func (s memoryStore) put(ctx context.Context, bucket, key, mime string, data []byte) error {
	s[bucket+key] = data
	return nil
}
func (s memoryStore) get(ctx context.Context, bucket, key string) ([]byte, error) {
	return s[bucket+key], nil
}

func TestT14Files(t *testing.T) {
	for _, backend := range []store{nil, memoryStore{}} {
		t.Run(fmt.Sprintf("%T", backend), func(t *testing.T) { exerciseFiles(t, backend) })
	}
}

func exerciseFiles(t *testing.T, backend store) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required with synthetic seed")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("SET LOCAL search_path=link,public")
	var synthetic bool
	if err := tx.QueryRow(ctx, "SELECT mobile='test:customer' FROM accounts WHERE id=2").Scan(&synthetic); err != nil || !synthetic {
		t.Fatal("synthetic DB required")
	}
	exec(`INSERT INTO forms VALUES(1,32,'[{"key":"image","kind":"photo"}]',false)`)
	exec(`UPDATE forms SET active=(version=32) WHERE bid=1 AND version=1`)
	exec(`UPDATE forms SET active=true WHERE bid=1 AND version=32`)
	now := time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC)
	c := &core.Call{Tx: tx, Origin: "http://localhost:3000", Params: map[string]string{}, ID: uuid.NewString, Now: func() time.Time { return now }}
	sessions := map[int64]string{}
	for _, actor := range []int64{1, 2, 3, 6} {
		sessions[actor] = uuid.NewString()
		exec("INSERT INTO sessions(id,actor,expires) VALUES($1,$2,$3)", sessions[actor], actor, now.Add(time.Hour))
	}
	router := chi.NewRouter()
	endpoints{tx, c.Now, backend, c.Origin}.mount(router)
	raw := picture(t)
	fetch := func(method, url string, actor int64, status int) {
		t.Helper()
		r := httptest.NewRequest(method, url, bytes.NewReader(raw))
		if actor != 0 {
			r.AddCookie(&http.Cookie{Name: "link_session", Value: sessions[actor]})
		}
		r.Header.Set("Content-Type", "image/png")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s got %d, want %d", method, w.Code, status)
		}
		if status == 200 && (w.Header().Get("Content-Type") != "image/png" || w.Header().Get("Cache-Control") != "private, no-store" || bytes.Contains(w.Body.Bytes(), []byte("synthetic-trailer"))) {
			t.Fatal("unsafe response")
		}
	}
	upload := func(kind string, actor int64) string {
		t.Helper()
		c.Actor, c.Session = actor, sessions[actor]
		c.Body = json.RawMessage(fmt.Sprintf(`{"bid":1,"kind":"%s","mime":"image/png","bytes":%d}`, kind, len(raw)))
		out, err := begin(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		v := out.(map[string]any)
		c.Params["media"] = v["media"].(string)
		url := v["put"].(string)
		if _, err := finish(ctx, c); err == nil {
			t.Fatal("finished missing image")
		}
		fetch("PUT", url, 3, 404)
		fetch("PUT", url, actor, 204)
		fetch("PUT", url, actor, 404)
		if _, err := finish(ctx, c); err != nil {
			t.Fatal(err)
		}
		return url
	}
	privateURL := upload("private", 2)
	fetch("GET", privateURL, 0, 404)
	c.Actor, c.Session = 1, sessions[1]
	if _, err := resource(ctx, c); err == nil {
		t.Fatal("access before submission")
	}
	exec(`INSERT INTO requests(bid,sid,customer,form_version,answers,state) VALUES(1,1,2,32,jsonb_build_object('image',$1::text),'pending')`, c.Params["media"])
	out, err := resource(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	signed := out.(map[string]any)["url"].(string)
	fetch("GET", signed, 1, 200)
	fetch("GET", signed, 2, 404)
	fetch("GET", signed, 0, 404)
	c.Actor, c.Session = 6, sessions[6]
	if _, err := resource(ctx, c); err == nil {
		t.Fatal("wrong specialist")
	}
	now = now.Add(signedLifetime)
	fetch("GET", signed, 1, 404)
	publicURL := upload("post", 1)
	fetch("GET", publicURL, 0, 404)
	exec("INSERT INTO posts(bid,image,visible) VALUES(1,$1,true)", c.Params["media"])
	fetch("GET", publicURL, 0, 200)
	exec("UPDATE businesses SET suspended=true WHERE id=1")
	fetch("GET", publicURL, 0, 404)
}
