package studio

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/vaghty/Link/apps/api/internal/core"
	"strings"
	"time"
)

type object = map[string]any

func slow() error { return core.Fail(429, "RATE_LIMIT", "یک دقیقه دیگر تلاش کن.") }
func rateKeys(c *core.Call) []string {
	var q struct{ Mobile, Challenge string }
	_ = json.Unmarshal(c.Body, &q)
	return []string{c.Op + "/target/" + q.Mobile + q.Challenge, c.Op + "/browser/" + c.Browser, c.Op + "/ip/" + c.IP}
}

var limit = []int{5, 15, 80}

// When configured, Redis is an independent perimeter gate. An outage is not
// a reason to bypass throttling. The per-challenge counter is always durable.
func RedisRate(client *redis.Client) func(context.Context, *core.Call) error {
	script := redis.NewScript("local count=redis.call('incr',KEYS[1]); if count==1 then redis.call('expire',KEYS[1],60) end; return count")
	return func(ctx context.Context, c *core.Call) error {
		for i, k := range rateKeys(c) {
			n, err := script.Run(ctx, client, []string{fmt.Sprintf("link:%x", sha256.Sum256([]byte(k)))}).Int()
			if err != nil {
				return err
			}
			if n > limit[i] {
				return slow()
			}
		}
		return nil
	}
}
func throttle(ctx context.Context, c *core.Call) error {
	for i, key := range rateKeys(c) {
		var hits int
		err := c.Tx.QueryRow(ctx, `insert into limits values($1,1,$2) on conflict(bucket) do update set
   hits=case when limits.until_at<=$3 then 1 else limits.hits+1 end,
   until_at=case when limits.until_at<=$3 then $2 else limits.until_at end returning hits`,
			fmt.Sprintf("%x", sha256.Sum256([]byte(key))), c.Now().Add(time.Minute), c.Now()).Scan(&hits)
		if err != nil {
			return err
		}
		if hits > limit[i] {
			return slow()
		}
	}
	return nil
}
func otp(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Mobile string }
	if json.Unmarshal(c.Body, &q) != nil || !strings.HasPrefix(q.Mobile, "0900000") {
		return nil, core.Fail(422, "SYNTHETIC_ONLY", "فقط شماره آزمایشی مجاز است.")
	}
	var id string
	err := c.Tx.QueryRow(ctx, "select id::text from challenges where intent=$1 and browser=$2 and mobile=$3", c.Intent, c.Browser, q.Mobile).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		if err = throttle(ctx, c); err != nil {
			return nil, err
		}
		id = c.ID()
		_, err = c.Tx.Exec(ctx, "insert into challenges(id,intent,mobile,browser,expires) values($1,$2,$3,$4,$5)", id, c.Intent, q.Mobile, c.Browser, c.Now().Add(2*time.Minute))
	}
	return object{"challenge": id, "retrySeconds": 60}, err
}
func verify(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Challenge, Code string }
	if err := json.Unmarshal(c.Body, &q); err != nil {
		return nil, core.Invalid()
	}
	if err := throttle(ctx, c); err != nil {
		return nil, err
	}
	var mobile string
	err := c.Tx.QueryRow(ctx, `update challenges set tries=tries+1 where id=$1 and browser=$2 and not used and expires>$3 and tries<5 returning mobile`, q.Challenge, c.Browser, c.Now()).Scan(&mobile)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err != nil || q.Code != "12345" {
		// Failed attempts consume budget even though no login occurred.
		c.CommitFailure = true
		return nil, core.Fail(422, "INVALID_CODE", "کد اشتباه است یا مهلت آن تمام شده است.")
	}
	if _, err = c.Tx.Exec(ctx, "update challenges set used=true where id=$1", q.Challenge); err != nil {
		return nil, err
	}
	aliases := map[string]string{"01": "owner", "02": "customer", "03": "second", "04": "admin", "05": "reader", "06": "specialist"}
	key := "test:" + mobile
	if alias := aliases[strings.TrimPrefix(mobile, "090000000")]; alias != "" {
		key = "test:" + alias
	}
	var actor int64
	err = c.Tx.QueryRow(ctx, `insert into accounts(mobile,verified_at) values($1,$2) on conflict(mobile) do update set verified_at=excluded.verified_at returning id`, key, c.Now()).Scan(&actor)
	if err != nil {
		return nil, err
	}
	if c.Session != "" {
		if _, err = logout(ctx, c); err != nil {
			return nil, err
		}
	}
	c.Session = c.ID()
	_, err = c.Tx.Exec(ctx, "insert into sessions(id,actor,expires) values($1,$2,$3)", c.Session, actor, c.Now().Add(24*time.Hour))
	if err != nil {
		return nil, err
	}
	var ids []int64
	err = c.Tx.QueryRow(ctx, "select array(select id from businesses where owner_id=$1 order by id)", actor).Scan(&ids)
	return object{"user": actor, "verified": true, "businesses": ids}, err
}
func logout(ctx context.Context, c *core.Call) (any, error) {
	_, err := c.Tx.Exec(ctx, `with revoked as (update sessions set revoked_at=$1 where id=$2 and revoked_at is null returning id)
 update devices set disabled_at=$1 where session_id in (select id from revoked)`, c.Now(), c.Session)
	return object{"state": "ok"}, err
}
func device(ctx context.Context, c *core.Call) (any, error) {
	id := c.Params["device"]
	if c.Op == "delete_devices_device" {
		_, err := c.Tx.Exec(ctx, "update devices set disabled_at=$1 where id=$2 and session_id=$3", c.Now(), id, c.Session)
		return object{"state": "disabled"}, err
	}
	var q struct{ Token string }
	if json.Unmarshal(c.Body, &q) != nil || len(q.Token) > 4096 {
		return nil, core.Invalid()
	}
	// Only a fingerprint is needed by synthetic delivery.
	tag, err := c.Tx.Exec(ctx, `insert into devices(id,session_id,token_ref) values($1,$2,$3) on conflict(id) do update set token_ref=excluded.token_ref,disabled_at=null,session_id=excluded.session_id where devices.session_id=$2 or devices.disabled_at is not null`, id, c.Session, fmt.Sprintf("%x", sha256.Sum256([]byte(q.Token))))
	if err == nil && tag.RowsAffected() == 0 {
		return nil, core.Denied()
	}
	return object{"state": "enabled"}, err
}
