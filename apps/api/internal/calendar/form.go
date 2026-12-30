package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type form struct {
	Version   int64           `json:"version"`
	Questions json.RawMessage `json:"questions"`
	Active    bool            `json:"active"`
}

func validQuestions(raw json.RawMessage) bool {
	var items []struct {
		question
		Label string
	}
	if json.Unmarshal(raw, &items) != nil || len(items) == 0 {
		return false
	}
	keys := map[string]bool{}
	for _, item := range items {
		if item.Key == "" || strings.TrimSpace(item.Key) != item.Key || keys[item.Key] || strings.TrimSpace(item.Label) == "" {
			return false
		}
		keys[item.Key] = true
		switch item.Kind {
		case "choice":
			if len(item.Choices) == 0 {
				return false
			}
			choices := map[string]bool{}
			for _, choice := range item.Choices {
				clean := strings.TrimSpace(choice)
				if clean == "" || choices[clean] {
					return false
				}
				choices[clean] = true
			}
		case "number":
			if item.Minimum != nil && item.Maximum != nil && *item.Minimum > *item.Maximum {
				return false
			}
		case "photo", "text":
		default:
			return false
		}
	}
	return true
}

func getForm(ctx context.Context, c *core.Call) (any, error) {
	var f form
	// The administration read model must not join private request data.
	err := c.Tx.QueryRow(ctx, `SELECT version,questions,active FROM forms WHERE bid=$1 ORDER BY version DESC LIMIT 1`, c.Num("bid")).Scan(&f.Version, &f.Questions, &f.Active)
	return f, resolve(err)
}

func putForm(ctx context.Context, c *core.Call) (any, error) {
	var f form
	if json.Unmarshal(c.Body, &f) != nil || !validQuestions(f.Questions) {
		return nil, core.Invalid()
	}
	bid := c.Num("bid")
	var owner, current int64
	// Serialize the first version under the business, even when no form row exists.
	err := c.Tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1 FOR UPDATE`, bid).Scan(&owner)
	if err != nil {
		return nil, resolve(err)
	}
	if owner != c.Actor {
		return nil, core.Denied()
	}
	err = c.Tx.QueryRow(ctx, `SELECT version FROM forms WHERE bid=$1 ORDER BY version DESC LIMIT 1`, bid).Scan(&current)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if f.Version != current || current != c.Version {
		return nil, core.Stale()
	}
	f.Version++
	if _, err := c.Tx.Exec(ctx, `UPDATE forms SET active=false WHERE bid=$1 AND active`, bid); err != nil {
		return nil, err
	}
	if _, err := c.Tx.Exec(ctx, `INSERT INTO forms(bid,version,questions,active) VALUES($1,$2,$3,$4)`, bid, f.Version, f.Questions, f.Active); err != nil {
		return nil, err
	}
	return f, c.Audit(ctx, entity("form", bid), map[string]any{"version": f.Version, "active": f.Active})
}
