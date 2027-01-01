package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
	"golang.org/x/text/unicode/norm"
	"strings"
	"unicode"
)

func normalize(text string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch r {
		case 'ي', 'ى':
			return 'ی'
		case 'ك':
			return 'ک'
		case 'ـ':
			return -1
		}
		if unicode.In(r, unicode.Mn, unicode.Cf) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKC.String(text)))
}

type rule struct{ Pattern, Mode string }
type policy []rule

func (p policy) matches(v string) bool {
	v = normalize(v)
	for _, r := range p {
		if r.Mode == "sequence" && strings.Contains(v, r.Pattern) {
			return true
		}
		if r.Mode == "word" {
			for _, w := range strings.FieldsFunc(v, func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsDigit(c) }) {
				if w == r.Pattern {
					return true
				}
			}
		}
	}
	return false
}
func (p policy) blocks(v any) bool {
	switch x := v.(type) {
	case string:
		return p.matches(x)
	case []any:
		for _, item := range x {
			if p.blocks(item) {
				return true
			}
		}
	case object:
		for k, val := range x {
			switch k {
			case "status", "image", "avatar", "kind", "key", "action", "gateway", "outcome", "term", "mime", "start", "token", "challenge", "code", "mobile":
				continue
			}
			if k == "answers" {
				if a, ok := val.(object); ok {
					for _, answer := range a {
						if p.blocks(answer) {
							return true
						}
					}
					continue
				}
			}
			if p.blocks(val) {
				return true
			}
		}
	}
	return false
}
func (p policy) filter(items []object) []object {
	keep := make([]object, 0, len(items))
	for _, item := range items {
		if !p.blocks(item) {
			keep = append(keep, item)
		}
	}
	return keep
}
func activeRules(ctx context.Context, c *core.Call) (policy, error) {
	rows, err := c.Tx.Query(ctx, "select coalesce(original_text,normalized),mode from rules where active")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (rule, error) {
		var r rule
		err := row.Scan(&r.Pattern, &r.Mode)
		r.Pattern = normalize(r.Pattern)
		return r, err
	})
}
func Check(ctx context.Context, c *core.Call) error {
	if len(c.Body) == 0 || strings.Contains(c.Op, "admin_rules") || c.Op == "post_otp" || c.Op == "post_verify" || c.Op == "post_admin_login" {
		return nil
	}
	var q object
	if json.Unmarshal(c.Body, &q) != nil {
		return core.Invalid()
	}
	p, err := activeRules(ctx, c)
	if err != nil {
		return err
	}
	if p.matches(c.Reason) {
		return core.Invalid()
	}
	for field, v := range q {
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			return core.Invalid()
		}
		if p.blocks(object{field: v}) {
			return &core.Problem{Status: 422, Code: "CONTENT_BLOCKED", Message: "متن این بخش را تغییر بده.", Field: field}
		}
	}
	return nil
}

const ruleSQL = `select jsonb_build_object('rule',id,'text',coalesce(original_text,normalized),'version',version,'mode',mode,'active',active) from rules `

func rules(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, ruleSQL+"where coalesce(original_text,normalized) ilike '%'||$1||'%' order by id desc limit 51 offset $2", c.Params["q"], c.Offset)
}
func testRule(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Sample, Text, Mode string }
	if json.Unmarshal(c.Body, &q) != nil || normalize(q.Text) == "" {
		return nil, core.Invalid()
	}
	p := policy{{normalize(q.Text), q.Mode}}
	// Count public content only. Never return a matching string or customer submission.
	rows, err := c.Tx.Query(ctx, `select unnest(array[name,slug,address,bio]) from businesses where published
 union all select caption from posts where visible and not deleted union all select title from services where active
 union all select body from reviews where not hidden`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var v *string
		if err = rows.Scan(&v); err != nil {
			return nil, err
		}
		if v != nil && p.matches(*v) {
			n++
		}
	}
	return object{"matched": p.matches(q.Sample), "count": n}, rows.Err()
}
func saveRule(ctx context.Context, c *core.Call) (any, error) {
	var q struct {
		Text, Mode string
		Active     bool
	}
	if json.Unmarshal(c.Body, &q) != nil {
		return nil, core.Invalid()
	}
	pattern := normalize(q.Text)
	if pattern == "" || len([]rune(pattern)) > 120 || q.Mode == "word" && !(policy{{pattern, q.Mode}}).matches(pattern) {
		return nil, core.Invalid()
	}
	id := c.Num("rule")
	if id == 0 {
		if err := c.Tx.QueryRow(ctx, "insert into rules(normalized,original_text,mode,active,version) values($1,$2,$3,$4,1) returning id", pattern, q.Text, q.Mode, q.Active).Scan(&id); err != nil {
			return nil, err
		}
	} else {
		tag, err := c.Tx.Exec(ctx, "update rules set normalized=$1,original_text=$2,mode=$3,active=$4,version=version+1 where id=$5 and version=$6", pattern, q.Text, q.Mode, q.Active, id, c.Version)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Stale()
		}
	}
	if err := c.Audit(ctx, fmt.Sprintf("rule:%d", id), object{"text": q.Text, "mode": q.Mode, "active": q.Active, "normalization": 1}); err != nil {
		return nil, err
	}
	return one(ctx, c, ruleSQL+"where id=$1", id)
}

const reportSQL = `select jsonb_strip_nulls(jsonb_build_object('booking',booking_id,'stars',stars,'body',body,'reply',reply,'hidden',hidden,'reason',report_reason,'version',version)) from reviews `

func reports(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, reportSQL+`where reported and coalesce(body,'') ilike '%'||$1||'%' order by booking_id desc limit 51 offset $2`, c.Params["q"], c.Offset)
}
func moderate(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Enabled bool }
	if json.Unmarshal(c.Body, &q) != nil {
		return nil, core.Invalid()
	}
	id := c.Num("booking")
	tag, err := c.Tx.Exec(ctx, "update reviews set hidden=not $1,version=version+1 where booking_id=$2 and version=$3 and reported", q.Enabled, id, c.Version)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, core.Stale()
	}
	if err = c.Audit(ctx, fmt.Sprintf("review:%d", id), object{"enabled": q.Enabled}); err != nil {
		return nil, err
	}
	return one(ctx, c, reportSQL+"where booking_id=$1", id)
}
func audit(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, `select jsonb_strip_nulls(jsonb_build_object('actor',actor,'target',target,'action',action,'at',at,
 'reason',case when action like '%admin%' then nullif(delta->>'reason','') end,
 'previousRial',delta#>'{change,previous,rial}','currentRial',delta#>'{change,current,rial}')) from audit where actor is not null and target ilike '%'||$1||'%' order by id desc limit 51 offset $2`, c.Params["q"], c.Offset)
}
