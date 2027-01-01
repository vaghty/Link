package studio

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/delivery"
)

type object = map[string]any

func slow() error { return core.Fail(429, "RATE_LIMIT", "یک دقیقه دیگر تلاش کن.") }

func (id *Identity) rateKeys(c *core.Call) []string {
	var q struct{ Mobile, Challenge, Login string }
	_ = json.Unmarshal(c.Body, &q)
	keys := []string{c.Op + "/target/" + q.Mobile + strings.ToLower(q.Challenge) + q.Login, c.Op + "/browser/" + c.Browser, c.Op + "/ip/" + c.IP}
	for i, k := range keys {
		if id == nil {
			keys[i] = fmt.Sprintf("%x", sha256.Sum256([]byte(k)))
		} else {
			keys[i] = fmt.Sprintf("%x", id.mac("rate/"+k))
		}
	}
	return keys
}

var limit = []int{5, 15, 80}

func RedisRate(client *redis.Client) func(context.Context, *core.Call) error {
	return (*Identity)(nil).RedisRate(client)
}

// Redis is an independent perimeter gate. An outage must not bypass
// throttling. Per-challenge and per-target budgets are durable in PostgreSQL.
func (id *Identity) RedisRate(client *redis.Client) func(context.Context, *core.Call) error {
	script := redis.NewScript("local count=redis.call('incr',KEYS[1]); if count==1 then redis.call('expire',KEYS[1],60) end; return count")
	return func(ctx context.Context, c *core.Call) error {
		for i, k := range id.rateKeys(c) {
			n, err := script.Run(ctx, client, []string{"link:" + k}).Int()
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

func (id *Identity) throttle(ctx context.Context, c *core.Call) error {
	for i, key := range id.rateKeys(c) {
		var hits int
		now := c.Now()
		err := c.Tx.QueryRow(ctx, `insert into limits values($1,1,$2) on conflict(bucket) do update set
   hits=case when limits.until_at<=$3 then 1 else limits.hits+1 end,
   until_at=case when limits.until_at<=$3 then $2 else limits.until_at end returning hits`,
			key, now.Add(time.Minute), now).Scan(&hits)
		if err != nil {
			return err
		}
		if hits > limit[i] {
			c.CommitFailure = true
			return slow()
		}
	}
	return nil
}

var phoneNumber = regexp.MustCompile(`^09[0-9]{9}$`)

func otp(ctx context.Context, c *core.Call) (any, error) {
	return (*Identity)(nil).issueOTP(ctx, c)
}

func (id *Identity) issueOTP(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Mobile string }
	if json.Unmarshal(c.Body, &q) != nil || !phoneNumber.MatchString(q.Mobile) {
		return nil, core.Invalid()
	}
	synthetic := strings.HasPrefix(q.Mobile, "0900000")
	if id == nil && !synthetic {
		return nil, core.Fail(422, "SYNTHETIC_ONLY", "فقط شماره آزمایشی مجاز است.")
	}
	if id != nil && synthetic {
		return nil, core.Invalid()
	}
	// The target bucket is locked first, serializing issuance for the same
	// phone across replicas through the cooldown check and outbox insert.
	if err := id.throttle(ctx, c); err != nil {
		return nil, err
	}
	var challenge string
	var matches bool
	err := c.Tx.QueryRow(ctx, `select id::text, browser=$2 and mobile=$3 and (otp_digest is null)=$4
		from challenges where intent=$1`, c.Intent, c.Browser, q.Mobile, id == nil).Scan(&challenge, &matches)
	if err == nil {
		if !matches {
			return nil, core.Fail(409, "KEY_REUSED", "این شناسه برای درخواست دیگری استفاده شده است.")
		}
		return object{"challenge": challenge, "retrySeconds": 60}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	now := c.Now()
	var recent bool
	err = c.Tx.QueryRow(ctx, `select exists(select from challenges where mobile=$1 and expires>$2
		and ($3::boolean=false or browser=$4))`, q.Mobile, now.Add(time.Minute), id == nil, c.Browser).Scan(&recent)
	if err != nil {
		return nil, err
	}
	if recent {
		c.CommitFailure = true
		return nil, slow()
	}
	// A resend supersedes the previous code in this browser only. A different
	// browser cannot invalidate a still-valid challenge by requesting an SMS.
	_, err = c.Tx.Exec(ctx, `update challenges set expires=$1,otp_ciphertext=null
		where mobile=$2 and browser=$3 and expires>$1 and not used`, now, q.Mobile, c.Browser)
	if err != nil {
		return nil, err
	}
	challenge = c.ID()
	var digest, ciphertext []byte
	var state any
	if id != nil {
		code, err := newCode()
		if err != nil {
			return nil, err
		}
		digest = id.digest(challenge, q.Mobile, code)
		ciphertext = id.box.Seal(nil, nil, []byte(code), []byte("otp/"+challenge+"/"+q.Mobile))
		state = "queued"
	}
	_, err = c.Tx.Exec(ctx, `insert into challenges(id,intent,mobile,browser,expires,otp_digest,otp_ciphertext,otp_state)
		values($1,$2,$3,$4,$5,$6,$7,$8)`, challenge, c.Intent, q.Mobile, c.Browser, now.Add(2*time.Minute), digest, ciphertext, state)
	if err != nil {
		return nil, err
	}
	if id != nil {
		if err = c.Emit(ctx, "otp.send", challenge, 0, object{}); err != nil {
			return nil, err
		}
	}
	return object{"challenge": challenge, "retrySeconds": 60}, nil
}

func verify(ctx context.Context, c *core.Call) (any, error) {
	return (*Identity)(nil).verifyOTP(ctx, c)
}

func (id *Identity) verifyOTP(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Challenge, Code string }
	if err := json.Unmarshal(c.Body, &q); err != nil {
		return nil, core.Invalid()
	}
	if err := id.throttle(ctx, c); err != nil {
		return nil, err
	}
	var mobile string
	var digest []byte
	var expires time.Time
	err := c.Tx.QueryRow(ctx, `update challenges set tries=tries+1 where id=$1 and browser=$2
		and not used and tries<5 and (otp_digest is null)=$3 and ($3 or sent_at is not null)
		returning mobile,otp_digest,expires`, q.Challenge, c.Browser, id == nil).Scan(&mobile, &digest, &expires)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	valid := err == nil && expires.After(c.Now())
	if id == nil {
		valid = valid && q.Code == "12345"
	} else {
		valid = valid && hmac.Equal(digest, id.digest(strings.ToLower(q.Challenge), mobile, q.Code))
	}
	if !valid {
		// Failed attempts consume budget even though no login occurred.
		c.CommitFailure = true
		return nil, core.Fail(422, "INVALID_CODE", "کد اشتباه است یا مهلت آن تمام شده است.")
	}
	if _, err = c.Tx.Exec(ctx, "update challenges set used=true, otp_ciphertext=null where id=$1", q.Challenge); err != nil {
		return nil, err
	}
	if id == nil {
		mobile = syntheticAccount(mobile)
	}
	return signIn(ctx, c, mobile)
}

func syntheticAccount(mobile string) string {
	aliases := map[string]string{"01": "owner", "02": "customer", "03": "second", "04": "admin", "05": "reader", "06": "specialist"}
	if alias := aliases[strings.TrimPrefix(mobile, "090000000")]; alias != "" {
		return "test:" + alias
	}
	return "test:" + mobile
}

func signIn(ctx context.Context, c *core.Call, mobile string) (any, error) {
	var actor int64
	err := c.Tx.QueryRow(ctx, `insert into accounts(mobile,verified_at) values($1,$2) on conflict(mobile) do update set verified_at=excluded.verified_at returning id`, mobile, c.Now()).Scan(&actor)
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
	_, err := c.Tx.Exec(ctx, `with revoked as (update sessions set revoked_at=$1 where id=$2 and revoked_at is null and not admin returning id)
		update devices set disabled_at=$1, token_cipher=null, token_ref='revoked:'||id::text
		where session_id in (select id from revoked)`, c.Now(), c.Session)
	return object{"state": "ok"}, err
}

func device(ctx context.Context, c *core.Call) (any, error) {
	return (*Identity)(nil).device(ctx, c)
}

func (id *Identity) device(ctx context.Context, c *core.Call) (any, error) {
	deviceID := c.Params["device"]
	if c.Op == "delete_devices_device" {
		_, err := c.Tx.Exec(ctx, "update devices set disabled_at=$1, token_cipher=null, token_ref='revoked:'||id::text where id=$2 and session_id=$3", c.Now(), deviceID, c.Session)
		return object{"state": "disabled"}, err
	}
	var q struct{ Token string }
	if json.Unmarshal(c.Body, &q) != nil || strings.TrimSpace(q.Token) == "" || len(q.Token) > 4096 {
		return nil, core.Invalid()
	}
	var ciphertext []byte
	if id != nil {
		var err error
		ciphertext, err = delivery.SealToken(id.key, deviceID, q.Token)
		if err != nil {
			return nil, err
		}
	}
	tag, err := c.Tx.Exec(ctx, `insert into devices(id,session_id,token_ref,token_cipher) values($1,$2,$3,$4)
		on conflict(id) do update set token_ref=excluded.token_ref,token_cipher=excluded.token_cipher,
		disabled_at=null,session_id=excluded.session_id
		where devices.session_id=$2 or devices.disabled_at is not null`, deviceID, c.Session, fmt.Sprintf("%x", sha256.Sum256([]byte(q.Token))), ciphertext)
	if err == nil && tag.RowsAffected() == 0 {
		return nil, core.Denied()
	}
	return object{"state": "enabled"}, err
}
