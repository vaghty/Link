package billing

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

func Handlers() map[string]core.Handler {
	return map[string]core.Handler{
		"get_tariffs":                   tariffs,
		"get_owner_bid_subscription":    subscription,
		"post_orders":                   createOrder,
		"get_orders_order":              getOrder,
		"post_orders_order_check":       checkOrder,
		"get_admin_orders":              adminOrders,
		"put_admin_prices_term":         updatePrice,
		"post_admin_orders_order_check": adminCheck,
	}
}

type tariff struct {
	Term       string `json:"term"`
	Version    int64  `json:"version"`
	Rial       int64  `json:"rial"`
	SavingRial int64  `json:"savingRial,omitempty"`
}

func tariffs(ctx context.Context, c *core.Call) (any, error) {
	return currentPrices(ctx, c.Tx, false)
}

func currentPrices(ctx context.Context, tx pgx.Tx, lock bool) ([]tariff, error) {
	sql := "SELECT term, version, rial FROM tariffs WHERE current_price ORDER BY term"
	if lock {
		sql += " FOR UPDATE"
	}
	rows, err := tx.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	prices, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tariff, error) {
		var p tariff
		err := row.Scan(&p.Term, &p.Version, &p.Rial)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	if len(prices) != 2 || !validPrice(prices[0].Rial) || !validPrice(prices[1].Rial) {
		return nil, core.Fail(503, "PRICES_UNAVAILABLE", "تعرفه‌ها در دسترس نیستند.")
	}
	prices[1].SavingRial = savings(prices[0].Rial, prices[1].Rial)
	return prices, nil
}

func updatePrice(ctx context.Context, c *core.Call) (any, error) {
	var input struct {
		Version, Rial int64
		Reason        string
	}
	term := c.Params["term"]
	if json.Unmarshal(c.Body, &input) != nil || !validPrice(input.Rial) || strings.TrimSpace(input.Reason) == "" || (term != "month" && term != "year") {
		return nil, core.Fail(422, "FIELD_INVALID", "مبلغ صحیح به تومان و دلیل تغییر را وارد کنید.")
	}
	// Serialize the two-price projection before choosing the old version.
	// A concurrent revision must be visible when the next SELECT starts.
	if _, err := c.Tx.Exec(ctx, "SELECT pg_advisory_xact_lock(21915,1)"); err != nil {
		return nil, err
	}
	prices, err := currentPrices(ctx, c.Tx, true)
	if err != nil {
		return nil, err
	}
	old := prices[0]
	if term == "year" {
		old = prices[1]
	}
	if old.Version != input.Version || old.Version != c.Version {
		return nil, priceChanged()
	}
	if _, err = c.Tx.Exec(ctx, "UPDATE tariffs SET current_price=false WHERE term=$1 AND version=$2", term, old.Version); err != nil {
		return nil, err
	}
	next := tariff{Term: term, Version: old.Version + 1, Rial: input.Rial}
	if _, err = c.Tx.Exec(ctx, "INSERT INTO tariffs(term,version,rial,current_price) VALUES($1,$2,$3,true)", term, next.Version, next.Rial); err != nil {
		return nil, err
	}
	if term == "year" {
		next.SavingRial = savings(prices[0].Rial, next.Rial)
	}
	return next, c.Audit(ctx, "tariff:"+term, map[string]any{"previous": old, "current": next, "reason": input.Reason})
}

func priceChanged() error {
	return core.Fail(412, "VERSION_CHANGED", "قیمت تغییر کرده است. تعرفهٔ تازه را بررسی و تأیید کنید.")
}

type order struct {
	ID        string    `json:"order"`
	Bid       int64     `json:"bid"`
	Rial      int64     `json:"rial"`
	Term      string    `json:"term"`
	Version   int64     `json:"version"`
	Gateway   string    `json:"gateway"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Redirect  string    `json:"redirect,omitempty"`
}

const selectOrders = `SELECT o.id::text,o.bid,o.rial,o.term,o.version,a.gateway,o.status,
    o.created_at,a.updated_at,coalesce(a.redirect,'')
    FROM orders o JOIN LATERAL (
        SELECT gateway,updated_at,redirect FROM attempts WHERE order_id=o.id
        ORDER BY updated_at DESC,id DESC LIMIT 1
    ) a ON true JOIN businesses b ON b.id=o.bid `

func scanOrder(row pgx.Row) (order, error) {
	var o order
	err := row.Scan(&o.ID, &o.Bid, &o.Rial, &o.Term, &o.Version, &o.Gateway, &o.State, &o.CreatedAt, &o.UpdatedAt, &o.Redirect)
	o.CreatedAt, o.UpdatedAt = o.CreatedAt.UTC(), o.UpdatedAt.UTC()
	if o.State != "pending" {
		o.Redirect = ""
	}
	return o, err
}

func getOrder(ctx context.Context, c *core.Call) (any, error) {
	return scanOrder(c.Tx.QueryRow(ctx, selectOrders+"WHERE o.id=$1 AND b.owner_id=$2", c.Params["order"], c.Actor))
}

func listOrders(ctx context.Context, c *core.Call, filter string, args ...any) ([]order, error) {
	rows, err := c.Tx.Query(ctx, selectOrders+filter, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (order, error) {
		o, err := scanOrder(row)
		o.Redirect = "" // Only a deliberate private checkout read may expose the provider URL.
		return o, err
	})
}

func adminOrders(ctx context.Context, c *core.Call) (any, error) {
	return listOrders(ctx, c, `WHERE ($1='' OR o.status=$1) AND ($2='' OR o.id::text=$2 OR b.slug=$2 OR position(lower($2) in lower(b.name))>0)
        ORDER BY o.created_at DESC,o.id DESC LIMIT 51 OFFSET $3`, c.Params["status"], c.Params["q"], c.Offset)
}

type subscriptionView struct {
	Synthetic bool       `json:"synthetic"`
	Status    string     `json:"status"`
	End       *time.Time `json:"end,omitempty"`
	GraceEnd  *time.Time `json:"graceEnd,omitempty"`
	MonthEnd  time.Time  `json:"monthEnd"`
	YearEnd   time.Time  `json:"yearEnd"`
	Orders    []order    `json:"orders"`
}

func subscription(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	s := subscriptionView{Synthetic: !c.RealProviders}
	var suspended bool
	err := c.Tx.QueryRow(ctx, `SELECT suspended,(SELECT max(ends) FROM grants WHERE bid=$1) FROM businesses WHERE id=$1 AND owner_id=$2 FOR SHARE`, bid, c.Actor).Scan(&suspended, &s.End)
	if err != nil {
		return nil, err
	}
	now := c.Now().UTC()
	s.Status = statusAt(now, s.End, suspended)
	if s.End != nil {
		end := s.End.UTC()
		grace := end.Add(gracePeriod)
		s.End, s.GraceEnd = &end, &grace
	}
	start := renewalStart(now, s.End)
	if s.MonthEnd, err = renewalEnd(start, "month"); err != nil {
		return nil, err
	}
	if s.YearEnd, err = renewalEnd(start, "year"); err != nil {
		return nil, err
	}
	s.Orders, err = listOrders(ctx, c, "WHERE o.bid=$1 ORDER BY o.created_at DESC,o.id DESC LIMIT 50", bid)
	return s, err
}

func createOrder(ctx context.Context, c *core.Call) (any, error) {
	var in struct {
		Bid, Version  int64
		Term, Gateway string
	}
	if json.Unmarshal(c.Body, &in) != nil || (in.Gateway != "vandar" && in.Gateway != "zarinpal") || (in.Term != "month" && in.Term != "year") {
		return nil, core.Fail(422, "FIELD_INVALID", "دوره و درگاه را انتخاب کنید.")
	}
	// Lock the business before reading unresolved attempts. This also serializes
	// against reconciliation and prevents two different checkout keys racing.
	var published, ready bool
	err := c.Tx.QueryRow(ctx, `SELECT published, nullif(trim(b.address),'') IS NOT NULL AND lat IS NOT NULL AND lon IS NOT NULL
        AND EXISTS (SELECT 1 FROM specialists s WHERE s.bid=b.id AND s.actor=b.owner_id AND s.active
            AND EXISTS (SELECT 1 FROM hours h WHERE h.bid=s.bid AND h.sid=s.id)
            AND (EXISTS (SELECT 1 FROM forms f WHERE f.bid=b.id AND active) OR
                EXISTS (SELECT 1 FROM offerings o JOIN services v ON v.bid=o.bid AND v.id=o.service
                    WHERE o.bid=s.bid AND o.sid=s.id AND v.active)))
        FROM businesses b WHERE id=$1 AND owner_id=$2 FOR UPDATE`, in.Bid, c.Actor).Scan(&published, &ready)
	if err != nil {
		return nil, err
	}
	if !published && !ready {
		return nil, core.Fail(409, "PAGE_INCOMPLETE", "ابتدا نشانی، پین، ساعت کار و مسیر نوبت‌گیری را تکمیل کنید.")
	}
	var unresolved bool
	err = c.Tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orders WHERE bid=$1 AND status IN ('pending','checking','review'))`, in.Bid).Scan(&unresolved)
	if err != nil {
		return nil, err
	}
	if unresolved {
		return nil, core.Fail(409, "ORDER_OPEN", "ابتدا وضعیت سفارش قبلی را پیگیری کنید.")
	}
	var rial int64
	err = c.Tx.QueryRow(ctx, "SELECT rial FROM tariffs WHERE term=$1 AND current_price AND version=$2 FOR SHARE", in.Term, in.Version).Scan(&rial)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, priceChanged()
	}
	if err != nil {
		return nil, err
	}
	if !validPrice(rial) {
		return nil, core.Fail(503, "PRICES_UNAVAILABLE", "تعرفه در دسترس نیست.")
	}
	now := c.Now().UTC()
	o := order{ID: c.ID(), Bid: in.Bid, Term: in.Term, Version: in.Version, Rial: rial, Gateway: in.Gateway, State: "pending", CreatedAt: now, UpdatedAt: now}
	_, err = c.Tx.Exec(ctx, "INSERT INTO orders(id,bid,term,version,rial,status,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)", o.ID, o.Bid, o.Term, o.Version, o.Rial, o.State, now)
	if err != nil {
		return nil, err
	}
	_, err = c.Tx.Exec(ctx, `INSERT INTO attempts(id,order_id,gateway,state,updated_at,next_check) VALUES($1,$2,$3,'queued',$4,$4)`, c.ID(), o.ID, o.Gateway, now)
	if err != nil {
		return nil, err
	}
	return o, c.Audit(ctx, "order:"+o.ID, map[string]any{"bid": o.Bid, "version": o.Version, "term": o.Term, "rial": o.Rial, "gateway": o.Gateway})
}

func checkOrder(ctx context.Context, c *core.Call) (any, error) { return requestCheck(ctx, c, false) }
func adminCheck(ctx context.Context, c *core.Call) (any, error) { return requestCheck(ctx, c, true) }

func requestCheck(ctx context.Context, c *core.Call, admin bool) (any, error) {
	o, err := scanOrder(c.Tx.QueryRow(ctx, selectOrders+"WHERE o.id=$1 AND ($2 OR b.owner_id=$3) FOR UPDATE OF o", c.Params["order"], admin, c.Actor))
	if err != nil {
		return nil, err
	}
	o.Redirect = ""
	if admin {
		var in struct{ Reason string }
		if json.Unmarshal(c.Body, &in) != nil || strings.TrimSpace(in.Reason) == "" {
			return nil, core.Fail(422, "FIELD_INVALID", "دلیل پیگیری را وارد کنید.")
		}
		if err = c.Audit(ctx, "order:"+o.ID, map[string]any{"reason": in.Reason, "status": o.State}); err != nil {
			return nil, err
		}
	}
	if o.State == "paid" || o.State == "failed" || (o.State == "review" && !admin) {
		return o, nil
	}
	now := c.Now().UTC()
	tag, err := c.Tx.Exec(ctx, `UPDATE attempts SET next_check=$2,updated_at=$2,state='checking'
        WHERE order_id=$1 AND provider_id IS NOT NULL AND lease_id IS NULL
        AND (state='pending' OR ($3 AND state IN ('checking','review')))`, o.ID, now, admin)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() > 0 {
		o.State, o.UpdatedAt = "checking", now
		_, err = c.Tx.Exec(ctx, "UPDATE orders SET status='checking' WHERE id=$1", o.ID)
	}
	return o, err
}
