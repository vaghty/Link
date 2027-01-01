package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/studio"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

func TestAdminSessionIsolation(t *testing.T) {
	const app = "https://app.example.invalid"
	const admin = "https://admin.example.invalid"
	const login = "/v1/admin/login"
	const businesses = "/v1/admin/businesses"
	ctx := context.Background()
	db := testdb.New(t)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	identity, err := studio.NewIdentity(key)
	if err != nil {
		t.Fatal(err)
	}
	password := uuid.NewString()
	var actor int64
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// RFC 6238 appendix B SHA-1 test vector, shortened to six digits.
		id, err := identity.ProvisionAdmin(ctx, tx, "test-reader", password, []byte("12345678901234567890"))
		if err != nil {
			return err
		}
		actor = id
		_, err = tx.Exec(ctx, "insert into admin_rights(actor,permission) values($1,'business.read')", actor)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(59, 0).UTC()
	handlers := Modules()
	maps.Copy(handlers, identity.Handlers())
	api := Server{Pool: db, Origin: app, AdminOrigin: admin, Now: func() time.Time { return now }, Handlers: handlers}
	router := api.Router()
	request := func(method, host, origin, path, body string, session *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, host+path, strings.NewReader(body))
		req.Host = strings.TrimPrefix(host, "https://")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		req.Header.Set("Idempotency-Key", uuid.NewString())
		if session != nil {
			req.AddCookie(session)
		}
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s: expected %d, got %d", method, path, want, out.Code)
		}
		return out
	}
	body := fmt.Sprintf(`{"login":"test-reader","password":%q,"totp":"287082"}`, password)
	request("POST", admin, app, login, body, nil, 403)
	request("POST", admin, "", login, body, nil, 403)
	request("POST", app, admin, login, body, nil, 403)
	ok := request("POST", admin, admin, login, body, nil, 200)
	cookies := ok.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("expected one admin cookie")
	}
	session := cookies[0]
	if session.Name != "__Host-link_admin" || session.Domain != "" || session.Path != "/" ||
		!session.Secure || !session.HttpOnly || session.MaxAge != 1800 || session.SameSite != http.SameSiteLaxMode {
		t.Fatal("invalid administrator cookie attributes")
	}
	replayed := request("POST", admin, admin, login, body, nil, 403)
	if len(replayed.Result().Cookies()) != 0 {
		t.Fatal("replayed TOTP issued a cookie")
	}
	read := request("GET", admin, admin, businesses, "", session, 200)
	if read.Header().Get("X-Admin-Permissions") != "business.read" {
		t.Fatal("unexpected permissions")
	}
	request("GET", admin, admin, "/v1/admin/audit", "", session, 403)
	request("GET", admin, admin, businesses, "", &http.Cookie{Name: "__Host-link_session", Value: session.Value}, 401)
	request("DELETE", app, app, "/v1/session", "", &http.Cookie{Name: "__Host-link_session", Value: session.Value}, 401)
	request("GET", app, admin, businesses, "", session, 403)
	request("GET", admin, app, businesses, "", session, 403)
	if _, err = db.Exec(ctx, "update admin_identities set enabled=false where actor=$1", actor); err != nil {
		t.Fatal(err)
	}
	request("GET", admin, admin, businesses, "", session, 401)
	now = time.Unix(1111111109, 0).UTC()
	newCode := fmt.Sprintf(`{"login":"test-reader","password":%q,"totp":"081804"}`, password)
	request("POST", admin, admin, login, newCode, nil, 403)
	now = time.Unix(59, 0).UTC()
	logout := request("DELETE", admin, admin, "/v1/admin/session", "", session, 200)
	cookies = logout.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != session.Name || cookies[0].MaxAge >= 0 {
		t.Fatal("admin logout did not clear the cookie")
	}
	if _, err = db.Exec(ctx, "update admin_identities set enabled=true where actor=$1", actor); err != nil {
		t.Fatal(err)
	}
	request("GET", admin, admin, businesses, "", session, 401)
}
