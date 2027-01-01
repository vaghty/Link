// Package httpapi binds the compiled contract to the transaction dispatcher.
package httpapi

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	schema "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

//go:embed routes.json
var routes []byte

//go:embed schemas.json
var schemas []byte

type route struct {
	Path, Method, Role string
	Body               bool
	Params             []struct {
		In, Name string
		Required bool
		Schema   struct {
			Type, Format string
			Enum         []string
		}
	}
	input, output *schema.Schema
	paged         bool
}
type Server struct {
	Pool         *pgxpool.Pool
	Now          func() time.Time
	ID           func() string
	Origin       string
	TrustedProxy netip.Prefix
	AdminOrigin  string // Set only for the independent HTTPS admin origin.
	Dependencies func(context.Context) error
	Handlers     map[string]core.Handler
	Rate         func(context.Context, *core.Call) error
}

func (s *Server) Router() chi.Router {
	if s.ID == nil {
		s.ID = uuid.NewString
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	var table map[string]route
	var doc any
	if err := json.Unmarshal(routes, &table); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(schemas, &doc); err != nil {
		panic(err)
	}
	compiler := schema.NewCompiler()
	compiler.AssertFormat()
	const uri = "https://vaghty.invalid/schema"
	if err := compiler.AddResource(uri, doc); err != nil {
		panic(err)
	}
	r := chi.NewRouter()
	r.Get("/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var n int
		if err := s.Pool.QueryRow(ctx, "select max(version_id) from public.goose_db_version where is_applied").Scan(&n); err != nil || n < 7 || (s.Dependencies != nil && s.Dependencies(ctx) != nil) {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	})
	for op, d := range table {
		if s.Handlers[op] == nil {
			panic("missing " + op)
		}
		prefix := uri + "#/components/schemas/" + op
		d.output = compiler.MustCompile(prefix + "_output")
		if d.Body {
			d.input = compiler.MustCompile(prefix + "_input")
		}
		for _, p := range d.Params {
			if p.Name == "cursor" {
				d.paged = true
			}
		}
		r.MethodFunc(d.Method, "/v1"+d.Path, func(w http.ResponseWriter, r *http.Request) { s.serve(w, r, d, op) })
	}
	return r
}

func cookie(r *http.Request, name string) string {
	if v, e := r.Cookie(name); e == nil && validUUID(v.Value) {
		return v.Value
	}
	return ""
}
func validUUID(v string) bool { return len(v) == 36 && uuid.Validate(v) == nil }
func (s *Server) parse(r *http.Request, d route, c *core.Call) error {
	c.IP, _, _ = net.SplitHostPort(r.RemoteAddr)
	// Only a configured edge may assert a client address. It must replace
	// X-Real-IP, never append or relay an incoming client header.
	if peer, err := netip.ParseAddr(c.IP); err == nil && s.TrustedProxy.Contains(peer.Unmap()) {
		if ip, err := netip.ParseAddr(r.Header.Get("X-Real-IP")); err == nil && ip.Zone() == "" {
			c.IP = ip.Unmap().String()
		}
	}
	origin := s.Origin
	if s.AdminOrigin != "" && (d.Role == "admin" || c.Op == "post_admin_login") {
		origin = s.AdminOrigin
	}
	// Anonymous reads are also used by internal SSR. All session reads and
	// mutations must arrive at the intended host, including admin login.
	if s.AdminOrigin != "" && (d.Role != "public" || r.Method != "GET") {
		if !strings.EqualFold(r.Host, strings.TrimPrefix(origin, "https://")) {
			return core.Denied()
		}
		if from := r.Header.Get("Origin"); from != "" && from != origin {
			return core.Denied()
		}
	}
	c.Origin = origin
	c.RealProviders = s.AdminOrigin != ""
	c.Session = cookie(r, core.CookieName(origin, "link_session"))
	c.AdminSession = cookie(r, core.CookieName(origin, "link_admin"))
	c.Browser = cookie(r, core.CookieName(origin, "link_browser"))
	if c.Browser == "" {
		c.Browser = c.ID()
	}
	if r.Method != "GET" {
		if from := r.Header.Get("Origin"); from != origin && (from != "" || s.AdminOrigin != "") {
			return core.Denied()
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			return core.Denied()
		}
	}
	for _, p := range d.Params {
		var v string
		switch p.In {
		case "header":
			v = r.Header.Get(p.Name)
		case "path":
			v = chi.URLParam(r, p.Name)
		case "query":
			v = r.URL.Query().Get(p.Name)
		}
		if v == "" && !p.Required {
			continue
		}
		if strings.TrimSpace(v) == "" || len(v) > 1024 {
			return core.Invalid()
		}
		if p.Schema.Type == "integer" {
			if n, e := strconv.ParseInt(v, 10, 64); e != nil || n < 1 {
				return core.Invalid()
			}
		}
		switch p.Schema.Format {
		case "uuid":
			if !validUUID(v) {
				return core.Invalid()
			}
		case "date":
			if _, e := time.Parse(time.DateOnly, v); e != nil {
				return core.Invalid()
			}
		}
		switch p.Name {
		case "If-Match":
			n, e := strconv.ParseInt(strings.Trim(v, "\""), 10, 64)
			if e != nil || n < 0 {
				return core.Stale()
			}
			c.Version = n
		case "Idempotency-Key":
			c.Intent = v
		case "X-Change-Reason":
			reason, err := url.PathUnescape(v)
			if err != nil || len(reason) > 512 {
				return core.Invalid()
			}
			c.Reason = strings.TrimSpace(reason)
		case "cursor":
			raw, e := base64.RawURLEncoding.DecodeString(v)
			if e != nil {
				return core.Invalid()
			}
			n, e := strconv.Atoi(string(raw))
			if e != nil || n < 0 || n > 1000000 {
				return core.Invalid()
			}
			c.Offset = n
		default:
			c.Params[p.Name] = v
		}
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 65537))
	if err != nil || len(b) > 65536 {
		return core.Invalid()
	}
	if !d.Body {
		if len(b) > 0 {
			return core.Invalid()
		}
		return nil
	}
	var value map[string]any
	if json.Unmarshal(b, &value) != nil || value == nil {
		return core.Invalid()
	}
	if c.Op == "post_otp" || c.Op == "post_verify" {
		for _, key := range []string{"mobile", "code"} {
			if v, ok := value[key].(string); ok {
				value[key] = strings.Map(func(r rune) rune {
					if r >= '۰' && r <= '۹' {
						return '0' + r - '۰'
					}
					if r >= '٠' && r <= '٩' {
						return '0' + r - '٠'
					}
					return r
				}, v)
			}
		}
	}
	if d.input.Validate(value) != nil {
		return core.Invalid()
	}
	if reason, ok := value["reason"].(string); d.Role == "admin" && ok {
		c.Reason = strings.TrimSpace(reason)
	}
	if d.Role == "admin" && c.Op != "post_admin_rules_test" && c.Reason == "" {
		return core.Invalid()
	}
	c.Body, err = json.Marshal(value)
	return err
}
func Problem(err error) *core.Problem {
	var p *core.Problem
	if errors.As(err, &p) {
		return p
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return &core.Problem{Status: 404, Code: "NOT_FOUND", Message: "این مورد در دسترس نیست."}
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		switch e.Code {
		case "23P01":
			return &core.Problem{Status: 409, Code: "SLOT_TAKEN", Message: "این ساعت پر شد. یک زمان دیگر انتخاب کن."}
		case "23505":
			return &core.Problem{Status: 409, Code: "DUPLICATE", Message: "این مورد قبلاً ثبت شده است."}
		case "23514", "23503", "22003", "22P02":
			return &core.Problem{Status: 422, Code: "FIELD_INVALID", Message: "اطلاعات واردشده را بررسی کن."}
		}
	}
	return &core.Problem{Status: 503, Code: "UNAVAILABLE", Message: "ارتباط برقرار نشد. دوباره تلاش کن."}
}
func (s *Server) serve(w http.ResponseWriter, r *http.Request, d route, op string) {
	start := time.Now()
	ctx, trace, finish := telemetry.Start(r.Context(), op)
	defer finish()
	r = r.WithContext(ctx)
	status, code := 200, "OK"
	defer func() {
		telemetry.Record(op, status, start)
		slog.Info("http", "route", op, "status", status, "code", code, "trace_id", trace, "latency_ms", time.Since(start).Milliseconds())
	}()
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Trace-ID", trace)
	c := &core.Call{Op: op, Params: map[string]string{}, Now: s.Now, ID: s.ID, Version: -1, Origin: s.Origin}
	err := s.parse(r, d, c)
	var body []byte
	if err == nil && s.Rate != nil && (op == "post_otp" || op == "post_verify" || op == "post_admin_login") {
		err = s.Rate(r.Context(), c)
	}
	if err == nil {
		body, err = s.execute(r.Context(), c, d)
	}
	if err != nil {
		p := Problem(err)
		status, code = p.Status, p.Code
		if status == 429 {
			w.Header().Set("Retry-After", "60")
		}
		if status == 503 {
			var e *pgconn.PgError
			if errors.As(err, &e) {
				slog.Warn("database", "sqlstate", e.Code, "route", op)
			}
		}
		v := map[string]string{"code": code, "message": p.Message, "traceId": trace}
		if p.Field != "" {
			v["field"] = p.Field
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
		return
	}
	set := func(name, value string, ttl int) {
		http.SetCookie(w, &http.Cookie{Name: core.CookieName(c.Origin, name), Value: value, HttpOnly: true, Secure: strings.HasPrefix(c.Origin, "https://"), Path: "/", SameSite: http.SameSiteLaxMode, MaxAge: ttl})
	}
	switch op {
	case "post_admin_login":
		set("link_admin", c.AdminSession, 1800)
	case "delete_admin_session":
		set("link_admin", "", -1)
	case "post_otp":
		set("link_browser", c.Browser, 600)
	case "post_verify":
		set("link_session", c.Session, 86400)
	case "delete_session":
		set("link_session", "", -1)
	}
	if c.Permissions != "" {
		w.Header().Set("X-Admin-Permissions", c.Permissions)
	}
	if d.paged {
		var list []json.RawMessage
		if json.Unmarshal(body, &list) == nil && len(list) > 50 {
			body, _ = json.Marshal(list[:50])
			q := r.URL.Query()
			q.Set("cursor", base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(c.Offset+50))))
			w.Header().Set("Link", "<"+r.URL.Path+"?"+q.Encode()+">; rel=\"next\"")
		}
	} else {
		var v struct{ Version int }
		if json.Unmarshal(body, &v) == nil {
			w.Header().Set("ETag", strconv.Quote(strconv.Itoa(v.Version)))
		}
	}
	_, _ = w.Write(body)
}
