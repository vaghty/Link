package studio

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
	"golang.org/x/crypto/bcrypt"
)

var loginName = regexp.MustCompile(`^[a-z0-9._-]{1,128}$`)

func disabledAdmin(context.Context, *core.Call) (any, error) {
	return nil, core.Denied()
}

func validLogin(login, password string) bool {
	return loginName.MatchString(login) && len(password) >= 12 && len(password) <= 72
}

// ProvisionAdmin is an offline operation. The caller owns the transaction,
// must assign explicit rights separately, and must never expose the secret
// or password via logs, command-line arguments, or an HTTP registration route.
func (id *Identity) ProvisionAdmin(ctx context.Context, tx pgx.Tx, login, password string, secret []byte) (int64, error) {
	if !validLogin(login, password) || len(secret) != 20 {
		return 0, core.Invalid()
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return 0, err
	}
	var actor int64
	err = tx.QueryRow(ctx, "insert into accounts(mobile,verified_at) values($1,now()) returning id", "admin:"+uuid.NewString()).Scan(&actor)
	if err != nil {
		return 0, err
	}
	sealed := id.box.Seal(nil, nil, secret, []byte("admin/"+login))
	_, err = tx.Exec(ctx, "insert into admin_identities(actor,login,password_hash,totp_secret) values($1,$2,$3,$4)", actor, login, hash, sealed)
	return actor, err
}

// RFC 6238, 30-second steps and six digits, using SHA-1 for compatibility
// with standard authenticator apps. A matched step is consumed only once.
func totp(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 15
	value := binary.BigEndian.Uint32(sum[offset:]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

func freshStep(secret []byte, code string, now time.Time, last int64) (int64, bool) {
	current := now.Unix() / 30
	for step := current - 1; step <= current+1; step++ {
		if step > last && subtle.ConstantTimeCompare([]byte(totp(secret, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func (id *Identity) adminLogin(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Login, Password, TOTP string }
	if json.Unmarshal(c.Body, &q) != nil || !validLogin(q.Login, q.Password) || len(q.TOTP) != 6 {
		return nil, core.Invalid()
	}
	if err := id.throttle(ctx, c); err != nil {
		return nil, err
	}
	var actor, last int64
	var hash, sealed []byte
	err := c.Tx.QueryRow(ctx, `select actor,password_hash,totp_secret,last_step from admin_identities
		where login=$1 and enabled for update`, q.Login).Scan(&actor, &hash, &sealed, &last)
	if errors.Is(err, pgx.ErrNoRows) {
		hash = id.dummyHash
	} else if err != nil {
		return nil, err
	}
	c.CommitFailure = true
	if bcrypt.CompareHashAndPassword(hash, []byte(q.Password)) != nil || actor == 0 {
		return nil, core.Denied()
	}
	secret, err := id.box.Open(nil, nil, sealed, []byte("admin/"+q.Login))
	if err != nil {
		return nil, err
	}
	now := c.Now()
	step, ok := freshStep(secret, q.TOTP, now, last)
	if !ok {
		return nil, core.Denied()
	}
	c.CommitFailure = false
	if _, err = c.Tx.Exec(ctx, "update admin_identities set last_step=$1 where actor=$2", step, actor); err != nil {
		return nil, err
	}
	if c.AdminSession != "" {
		if _, err = c.Tx.Exec(ctx, "update sessions set revoked_at=$1 where id=$2 and admin and revoked_at is null", now, c.AdminSession); err != nil {
			return nil, err
		}
	}
	c.AdminSession = c.ID()
	if _, err = c.Tx.Exec(ctx, "insert into sessions(id,actor,expires,admin) values($1,$2,$3,true)", c.AdminSession, actor, now.Add(30*time.Minute)); err != nil {
		return nil, err
	}
	c.Actor = actor
	return object{"state": "ok"}, c.Audit(ctx, "admin:session", object{"state": "active"})
}

func adminLogout(ctx context.Context, c *core.Call) (any, error) {
	_, err := c.Tx.Exec(ctx, "update sessions set revoked_at=$1 where id=$2 and admin and revoked_at is null", c.Now(), c.AdminSession)
	if err != nil {
		return nil, err
	}
	return object{"state": "ok"}, c.Audit(ctx, "admin:session", object{"state": "revoked"})
}
