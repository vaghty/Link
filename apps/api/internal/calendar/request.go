package calendar

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type request struct {
	ID        int64           `json:"request"`
	Bid       int64           `json:"bid"`
	Sid       int64           `json:"sid"`
	Name      string          `json:"businessName"`
	Version   int64           `json:"formVersion"`
	CreatedAt time.Time       `json:"createdAt"`
	Questions json.RawMessage `json:"questions,omitempty"`
	Answers   json.RawMessage `json:"answers"`
	State     string          `json:"state"`
	Reason    string          `json:"reason,omitempty"`
	Proposal  int64           `json:"proposal,omitempty"`
}

const requestSQL = `SELECT r.id,r.bid,r.sid,x.name,r.form_version,r.created_at,
    CASE WHEN r.state='offered' AND p.deadline<=$1 THEN 'expired' ELSE r.state END,
    coalesce(r.reason,''),coalesce(p.id,0),`

const requestFrom = ` FROM requests r JOIN businesses x ON x.id=r.bid
    LEFT JOIN proposals p ON p.request_id=r.id AND p.state='open'`

func scanRequest(row pgx.Row) (request, error) {
	var r request
	err := row.Scan(&r.ID, &r.Bid, &r.Sid, &r.Name, &r.Version, &r.CreatedAt, &r.State, &r.Reason, &r.Proposal, &r.Answers, &r.Questions)
	r.CreatedAt = r.CreatedAt.UTC()
	return r, resolve(err)
}

func readRequest(ctx context.Context, c *core.Call, id int64, lock bool) (request, error) {
	sql := requestSQL + "r.answers,f.questions" + requestFrom + " JOIN forms f ON f.bid=r.bid AND f.version=r.form_version" + " WHERE r.id=$2"
	if lock {
		sql += " FOR UPDATE OF r"
	}
	return scanRequest(c.Tx.QueryRow(ctx, sql, c.Now(), id))
}

func getRequest(ctx context.Context, c *core.Call) (any, error) {
	id := c.Num("request")
	if _, err := parties(ctx, c, "request", id, false); err != nil {
		return nil, err
	}
	return readRequest(ctx, c, id, false)
}

func listRequests(ctx context.Context, c *core.Call) (any, error) {
	// The inbox only needs metadata. Never prefetch private answers or media identifiers.
	sql := requestSQL + "'{}'::jsonb,NULL::jsonb" + requestFrom
	args := []any{c.Now(), c.Actor, c.Offset}
	if c.Op == "get_owner_bid_requests" {
		sql += ` JOIN specialists sp ON sp.bid=r.bid AND sp.id=r.sid
            WHERE sp.actor=$2 AND sp.active AND r.bid=$4`
		args = append(args, c.Num("bid"))
	} else {
		sql += " WHERE r.customer=$2"
	}
	rows, err := c.Tx.Query(ctx, sql+" ORDER BY r.created_at DESC,r.id DESC LIMIT 51 OFFSET $3", args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (request, error) { return scanRequest(r) })
}

func submit(ctx context.Context, c *core.Call) (any, error) {
	var input struct {
		Bid, Sid, FormVersion int64
		Answers               map[string]json.RawMessage
	}
	if json.Unmarshal(c.Body, &input) != nil || input.Answers == nil {
		return nil, core.Invalid()
	}
	d, err := loadDiary(ctx, c, calendarKey{input.Bid, input.Sid}, true)
	if err != nil {
		return nil, err
	}
	if c.Actor == d.specialist || !d.accepts(c.Now()) {
		return nil, unavailable()
	}
	var form []question
	err = c.Tx.QueryRow(ctx, `SELECT questions FROM forms WHERE bid=$1 AND version=$2 AND active FOR SHARE`, d.bid, input.FormVersion).Scan(&form)
	if err == pgx.ErrNoRows {
		return nil, core.Stale()
	}
	if err != nil {
		return nil, err
	}
	photos, ok := validateAnswers(form, input.Answers)
	if !ok {
		return nil, core.Invalid()
	}
	for _, value := range photos {
		id, e := uuid.Parse(value)
		if e != nil || value != id.String() {
			return nil, core.Invalid()
		}
		var allowed bool
		err = c.Tx.QueryRow(ctx, `SELECT ready AND kind='private' AND uploader=$1 FROM media WHERE bid=$2 AND id=$3 FOR SHARE`, c.Actor, d.bid, id).Scan(&allowed)
		if err != nil && err != pgx.ErrNoRows {
			return nil, err
		}
		if !allowed {
			return nil, core.Invalid()
		}
	}
	now := c.Now()
	if !d.accepts(now) {
		return nil, unavailable()
	}
	var id int64
	err = c.Tx.QueryRow(ctx, `INSERT INTO requests(bid,sid,customer,form_version,answers,state,created_at)
        VALUES ($1,$2,$3,$4,$5,'pending',$6) RETURNING id`,
		d.bid, d.sid, c.Actor, input.FormVersion, input.Answers, now).Scan(&id)
	if err != nil {
		return nil, err
	}
	s := scope{d, c.Actor}
	return s.requestEvent(ctx, c, id, "submitted", d.specialist)
}

func (s scope) requestEvent(ctx context.Context, c *core.Call, id int64, event string, recipient int64) (request, error) {
	r, err := readRequest(ctx, c, id, false)
	if err != nil {
		return r, err
	}
	target := entity("request", id)
	if err := c.Audit(ctx, target, map[string]string{"event": event}); err != nil {
		return r, err
	}
	return r, s.emit(ctx, c, "request."+event, target, r.Version, recipient)
}

func changeRequest(ctx context.Context, c *core.Call) (any, error) {
	id := c.Num("request")
	s, err := parties(ctx, c, "request", id, true)
	if err != nil {
		return nil, err
	}
	withdrawing := c.Op == "post_requests_request_withdraw"
	if (withdrawing && c.Actor != s.customer) || (!withdrawing && !s.isProvider(c.Actor)) {
		return nil, core.Missing()
	}
	if err := s.expire(ctx, c); err != nil {
		return nil, err
	}
	r, err := readRequest(ctx, c, id, true)
	if err != nil {
		return nil, err
	}
	switch r.State {
	case "pending", "offered", "expired":
	default:
		return nil, conflict()
	}
	if c.Op == "post_requests_request_quotes" {
		var input struct {
			Title   string
			Minutes int
			Rial    int64
			Start   time.Time
		}
		if json.Unmarshal(c.Body, &input) != nil || strings.TrimSpace(input.Title) == "" || input.Minutes <= 0 ||
			input.Minutes > 1440 || input.Rial <= 0 || input.Rial%10 != 0 {
			return nil, core.Invalid()
		}
		if !s.accepts(c.Now()) {
			return nil, unavailable()
		}
		// Both releasing the previous hold and creating its replacement belong to this transaction.
		if err := s.closePending(ctx, c, id, 0, "replaced"); err != nil {
			return nil, err
		}
		t := terms{Title: input.Title, Rial: input.Rial, Minutes: input.Minutes, Address: s.address}
		return s.offer(ctx, c, id, 0, t, input.Start, s.paidUntil.Add(168*time.Hour))
	}
	var input struct{ Reason string }
	state := "withdrawn"
	if !withdrawing {
		state = "declined"
		if json.Unmarshal(c.Body, &input) != nil || strings.TrimSpace(input.Reason) == "" {
			return nil, core.Invalid()
		}
	}
	if err := s.closePending(ctx, c, id, 0, "withdrawn"); err != nil {
		return nil, err
	}
	_, err = c.Tx.Exec(ctx, `UPDATE requests SET state=$1,reason=nullif($2,'') WHERE id=$3`, state, input.Reason, id)
	if err != nil {
		return nil, err
	}
	return s.requestEvent(ctx, c, id, state, s.other(c.Actor))
}
