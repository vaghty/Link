package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vaghty/Link/apps/api/internal/access"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/studio"
	"maps"
	"math/rand/v2"
	"strings"
	"time"
)

func permission(op string) string {
	switch op {
	case "get_admin_audit":
		return "audit.read"
	case "get_admin_orders":
		return "billing.read"
	case "post_admin_orders_order_check":
		return "billing.reconcile"
	case "put_admin_prices_term":
		return "pricing.write"
	case "put_admin_businesses_bid_services_service":
		return "service.write"
	case "get_admin_businesses", "get_admin_services", "get_admin_businesses_bid_form":
		return "business.read"
	case "put_admin_businesses_bid", "put_admin_businesses_bid_profile":
		return "business.write"
	case "get_admin_reports", "put_admin_reports_booking", "get_admin_rules", "post_admin_rules", "put_admin_rules_rule", "post_admin_rules_test":
		return "moderate"
	}
	return ""
}
func (s *Server) authorize(ctx context.Context, c *core.Call, d route) error {
	if d.Role == "public" {
		return nil
	}
	unauth := core.Fail(401, "LOGIN_REQUIRED", "ابتدا وارد حساب شو.")
	session := c.Session
	// In the synthetic fixture only, OTP aliases stand in for admin identities.
	// A privileged session can never be used as an ordinary account, or vice versa.
	admin := d.Role == "admin" && s.AdminOrigin != ""
	if admin {
		session = c.AdminSession
	}
	if session == "" {
		return unauth
	}
	query := "select actor from sessions where id=$1 and not admin and revoked_at is null and expires>$2 for share"
	switch {
	case c.Op == "delete_session":
		query = "select actor from sessions where id=$1 and not admin and expires>$2 for update"
	case admin && c.Op == "delete_admin_session":
		query = "select actor from sessions where id=$1 and admin and expires>$2 for update"
	case admin:
		query = `select s.actor from sessions s join admin_identities a on a.actor=s.actor
   where s.id=$1 and s.admin and a.enabled and s.revoked_at is null and s.expires>$2 for share`
	}
	if err := c.Tx.QueryRow(ctx, query, session, c.Now()).Scan(&c.Actor); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return unauth
		}
		return err
	}
	rights := access.New(c.Tx)
	switch {
	case admin && c.Op == "delete_admin_session":
		return nil
	case d.Role == "admin":
		if permission(c.Op) == "" {
			return core.Denied()
		}
		_, err := rights.CheckPermission(ctx, access.CheckPermissionParams{Actor: c.Actor, Permission: permission(c.Op)})
		if errors.Is(err, pgx.ErrNoRows) {
			return core.Denied()
		}
		if err != nil {
			return err
		}
		c.Permissions, err = rights.Permissions(ctx, c.Actor)
		return err
	case d.Role == "owner" && c.Num("bid") > 0:
		_, err := rights.CheckOwner(ctx, access.CheckOwnerParams{ID: c.Num("bid"), OwnerID: c.Actor})
		return err
	}
	return nil
}
func (s *Server) execute(ctx context.Context, c *core.Call, d route) ([]byte, error) {
	// Every serialization retry starts at authorization and command acquisition.
	for attempt := 0; ; attempt++ {
		call := *c
		call.Params = maps.Clone(c.Params)
		out, err := s.once(ctx, &call, d)
		var db *pgconn.PgError
		if attempt == 3 || !errors.As(err, &db) || (db.Code != "40001" && db.Code != "40P01") {
			c.Permissions = call.Permissions
			c.Session = call.Session
			c.AdminSession = call.AdminSession
			return out, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(rand.IntN(20)+1) * time.Millisecond):
		}
	}
}
func command(ctx context.Context, c *core.Call) (string, []byte, error) {
	var ids struct{ Bid int64 }
	if len(c.Body) > 0 {
		if err := json.Unmarshal(c.Body, &ids); err != nil {
			return "", nil, core.Invalid()
		}
	}
	scope := fmt.Sprintf("%s/%v/%d", c.Op, c.Params, ids.Bid)
	if strings.Contains(c.Op, "device") || c.Op == "delete_session" {
		scope += "/" + fmt.Sprintf("%x", sha256.Sum256([]byte(c.Session)))
	}
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%s", c.Body, c.Version, c.Reason))))
	// A conflicting INSERT waits for the first transaction to commit or roll back.
	tag, err := c.Tx.Exec(ctx, "insert into commands(actor,scope,key,input_digest) values($1,$2,$3,$4) on conflict do nothing", c.Actor, scope, c.Intent, digest)
	if err != nil || tag.RowsAffected() == 1 {
		return scope, nil, err
	}
	var saved string
	var result []byte
	if err = c.Tx.QueryRow(ctx, "select input_digest,result from commands where actor=$1 and scope=$2 and key=$3", c.Actor, scope, c.Intent).Scan(&saved, &result); err != nil {
		return "", nil, err
	}
	if saved != digest {
		return "", nil, core.Fail(409, "KEY_REUSED", "این شناسه برای درخواست دیگری استفاده شده است.")
	}
	return scope, result, nil
}
func (s *Server) once(ctx context.Context, c *core.Call, d route) ([]byte, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	c.Tx = tx
	if err = s.authorize(ctx, c, d); err != nil {
		return nil, err
	}
	var scope string
	var saved []byte
	if c.Actor > 0 && c.Intent != "" {
		scope, saved, err = command(ctx, c)
		if err != nil {
			return nil, err
		}
	}
	if len(saved) > 0 {
		if strings.Contains(c.Op, "requests") && !strings.HasSuffix(c.Op, "quotes") {
			var v map[string]any
			if err = json.Unmarshal(saved, &v); err != nil {
				return nil, err
			}
			var answers any
			// Fetch the immutable answer only after checking the same customer's or specialist's rights.
			err = tx.QueryRow(ctx, `select r.answers from requests r join specialists s on (r.bid,r.sid)=(s.bid,s.id) where r.id=$1 and (r.customer=$2 or (s.actor=$2 and s.active))`, v["request"], c.Actor).Scan(&answers)
			if err != nil {
				return nil, err
			}
			v["answers"] = answers
			return json.Marshal(v)
		}
		return saved, nil
	}
	if err = studio.Check(ctx, c); err != nil {
		return nil, err
	}
	value, err := s.Handlers[c.Op](ctx, c)
	if err != nil {
		if c.CommitFailure && c.Actor == 0 {
			if e := tx.Commit(ctx); e != nil {
				return nil, e
			}
		}
		return nil, err
	}
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var v any
	if err = json.Unmarshal(body, &v); err != nil {
		return nil, err
	}
	if err = d.output.Validate(v); err != nil {
		return nil, fmt.Errorf("contract %s: %w", c.Op, err)
	}
	if scope != "" {
		if m, ok := v.(map[string]any); ok {
			delete(m, "answers")
		}
		if _, err = tx.Exec(ctx, "update commands set result=$1 where actor=$2 and scope=$3 and key=$4", v, c.Actor, scope, c.Intent); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return body, nil
}
