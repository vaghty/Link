package studio

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

func newTestIdentity(t *testing.T) *Identity {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	id, err := NewIdentity(key)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestIdentityKeyAndTOTP(t *testing.T) {
	if _, err := NewIdentity(nil); err == nil {
		t.Fatal("missing identity key was accepted")
	}
	// RFC 6238 appendix B, SHA-1 test vector truncated to six digits.
	secret := []byte("12345678901234567890")
	now := time.Unix(59, 0)
	if got := totp(secret, 1); got != "287082" {
		t.Fatal("bad TOTP")
	}
	if _, ok := freshStep(secret, "287082", now, 1); ok {
		t.Fatal("replayed TOTP")
	}
	if _, ok := freshStep(secret, "287082", now.Add(time.Minute), 0); ok {
		t.Fatal("expired TOTP")
	}
	if _, ok := freshStep(secret, "287082", now.Add(time.Second), 0); !ok {
		t.Fatal("adjacent step rejected")
	}
}

type identityFixture struct {
	pool    *pgxpool.Pool
	id      *Identity
	now     time.Time
	browser string
}

func setupIdentity(t *testing.T) *identityFixture {
	t.Helper()
	return &identityFixture{testdb.New(t), newTestIdentity(t), time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC), uuid.NewString()}
}

func (f *identityFixture) call(op, body string) *core.Call {
	return &core.Call{Op: op, Body: []byte(body), Intent: uuid.NewString(), ID: uuid.NewString,
		Browser: f.browser, IP: "192.0.2.1", Now: func() time.Time { return f.now }}
}

func (f *identityFixture) execute(c *core.Call) (any, error) {
	ctx := context.Background()
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	c.Tx = tx
	v, err := f.id.Handlers()[c.Op](ctx, c)
	if err == nil || c.CommitFailure {
		if e := tx.Commit(ctx); e != nil {
			return nil, e
		}
	}
	return v, err
}

func expectIdentityError(t *testing.T, err error, code string) {
	t.Helper()
	var p *core.Problem
	if !errors.As(err, &p) || p.Code != code {
		t.Fatalf("want %s, got %v", code, err)
	}
}

func TestT04OTPAndSession(t *testing.T) {
	f := setupIdentity(t)
	ctx := context.Background()
	const mobile = "09100000000"
	issue := f.call("post_otp", `{"mobile":"09100000000"}`)
	first, err := f.execute(issue)
	if err != nil {
		t.Fatal(err)
	}
	challenge := first.(object)["challenge"].(string)
	duplicate := f.call("post_otp", string(issue.Body))
	duplicate.Intent = issue.Intent
	replay, err := f.execute(duplicate)
	if err != nil || replay.(object)["challenge"] != challenge {
		t.Fatal("same-key issuance did not return the same challenge")
	}
	duplicate.Browser = uuid.NewString()
	_, err = f.execute(duplicate)
	expectIdentityError(t, err, "KEY_REUSED")
	second := f.call("post_otp", string(issue.Body))
	second.Browser = uuid.NewString()
	_, err = f.execute(second)
	expectIdentityError(t, err, "RATE_LIMIT")
	var cipher []byte
	if err = f.pool.QueryRow(ctx, "select otp_ciphertext from challenges where id=$1", challenge).Scan(&cipher); err != nil {
		t.Fatal(err)
	}
	code, err := f.id.OpenOTP(challenge, mobile, cipher)
	if err != nil || len(code) != 5 {
		t.Fatal("cannot open challenge")
	}
	if _, err = f.id.OpenOTP(uuid.NewString(), mobile, cipher); err == nil {
		t.Fatal("ciphertext accepted for another challenge")
	}
	var queued int
	if err = f.pool.QueryRow(ctx, "select count(*) from outbox where topic='otp.send' and entity=$1 and payload='{}'", challenge).Scan(&queued); err != nil || queued != 1 {
		t.Fatal("expected one delivery without sensitive payload")
	}
	body := fmt.Sprintf(`{"challenge":%q,"code":%q}`, challenge, code)
	_, err = f.execute(f.call("post_verify", body))
	expectIdentityError(t, err, "INVALID_CODE")
	if _, err = f.pool.Exec(ctx, "update challenges set sent_at=$1,otp_state='accepted',otp_ciphertext=null where id=$2", f.now, challenge); err != nil {
		t.Fatal(err)
	}
	another := f.call("post_verify", body)
	another.Browser = uuid.NewString()
	_, err = f.execute(another)
	expectIdentityError(t, err, "INVALID_CODE")
	success := make(chan string, 2)
	failures := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := f.call("post_verify", body)
			_, err := f.execute(c)
			if err != nil {
				failures <- err
				return
			}
			success <- c.Session
		}()
	}
	wg.Wait()
	if len(success) != 1 || len(failures) != 1 {
		t.Fatal("expected exactly one session")
	}
	expectIdentityError(t, <-failures, "INVALID_CODE")
	session := <-success
	var count int
	err = f.pool.QueryRow(ctx, `select count(*) from accounts a join sessions s on s.actor=a.id
		where s.id=$1 and not s.admin and not exists(select from bookings where customer=a.id)
		and not exists(select from requests where customer=a.id)`, session).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal("OTP must only issue a customer session")
	}
	device := f.call("put_devices_device", `{"token":"synthetic-test-token"}`)
	device.Session = session
	device.Params = map[string]string{"device": uuid.NewString()}
	if _, err = f.execute(device); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Minute)
	reissued, err := f.execute(f.call("post_otp", string(issue.Body)))
	if err != nil {
		t.Fatal(err)
	}
	next := reissued.(object)["challenge"]
	if _, err = f.pool.Exec(ctx, "update challenges set sent_at=$1,otp_state='accepted' where id=$2", f.now, next); err != nil {
		t.Fatal(err)
	}
	if err = f.pool.QueryRow(ctx, "select otp_ciphertext from challenges where id=$1", next).Scan(&cipher); err != nil {
		t.Fatal(err)
	}
	code, err = f.id.OpenOTP(next.(string), mobile, cipher)
	if err != nil {
		t.Fatal(err)
	}
	rotate := f.call("post_verify", fmt.Sprintf(`{"challenge":%q,"code":%q}`, next, code))
	rotate.Session = session
	if _, err = f.execute(rotate); err != nil || rotate.Session == session {
		t.Fatal("session did not rotate")
	}
	err = f.pool.QueryRow(ctx, `select count(*) from sessions s join devices d on d.session_id=s.id
		where s.id=$1 and s.revoked_at is not null and d.disabled_at is not null and d.token_cipher is null`, session).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal("old session or device survived rotation")
	}
	device = f.call("put_devices_device", `{"token":"synthetic-test-token"}`)
	device.Session = rotate.Session
	device.Params = map[string]string{"device": uuid.NewString()}
	if _, err = f.execute(device); err != nil {
		t.Fatal("disabled token prevented new registration")
	}
}

func TestIdentityResend(t *testing.T) {
	f := setupIdentity(t)
	issue := f.call("post_otp", `{"mobile":"09100000000"}`)
	first, err := f.execute(issue)
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Minute)
	if _, err = f.execute(f.call("post_otp", string(issue.Body))); err != nil {
		t.Fatal(err)
	}
	var revoked bool
	err = f.pool.QueryRow(context.Background(), `select expires<=$1 and otp_ciphertext is null
		from challenges where id=$2`, f.now, first.(object)["challenge"]).Scan(&revoked)
	if err != nil || !revoked {
		t.Fatal("previous challenge survived resend")
	}
}

func TestIdentityExpiryAndAttemptLimit(t *testing.T) {
	f := setupIdentity(t)
	ctx := context.Background()
	for _, expired := range []bool{true, false} {
		issue := f.call("post_otp", `{"mobile":"09100000000"}`)
		v, err := f.execute(issue)
		if err != nil {
			t.Fatal(err)
		}
		challenge := v.(object)["challenge"].(string)
		var cipher []byte
		if err = f.pool.QueryRow(ctx, `update challenges set sent_at=$1,otp_state='accepted'
			where id=$2 returning otp_ciphertext`, f.now, challenge).Scan(&cipher); err != nil {
			t.Fatal(err)
		}
		code, err := f.id.OpenOTP(challenge, "09100000000", cipher)
		if err != nil {
			t.Fatal(err)
		}
		if expired {
			f.now = f.now.Add(2 * time.Minute)
		} else {
			wrong := "00000"
			if code == wrong {
				wrong = "11111"
			}
			for range 5 {
				_, err = f.execute(f.call("post_verify", fmt.Sprintf(`{"challenge":%q,"code":%q}`, challenge, wrong)))
				expectIdentityError(t, err, "INVALID_CODE")
			}
			f.now = f.now.Add(time.Minute)
		}
		_, err = f.execute(f.call("post_verify", fmt.Sprintf(`{"challenge":%q,"code":%q}`, challenge, code)))
		expectIdentityError(t, err, "INVALID_CODE")
	}
}

func TestAdminIdentityAndMFA(t *testing.T) {
	f := setupIdentity(t)
	ctx := context.Background()
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	password := uuid.NewString()
	var actor int64
	err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		var err error
		actor, err = f.id.ProvisionAdmin(ctx, tx, "test-reader", password, secret)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	login := func(password, code string) *core.Call {
		return f.call("post_admin_login", fmt.Sprintf(`{"login":"test-reader","password":%q,"totp":%q}`, password, code))
	}
	code := totp(secret, f.now.Unix()/30)
	_, err = f.execute(login(uuid.NewString(), code))
	expectIdentityError(t, err, "FORBIDDEN")
	_, err = f.execute(login(password, totp(secret, f.now.Unix()/30-5)))
	expectIdentityError(t, err, "FORBIDDEN")
	c := login(password, code)
	if _, err = f.execute(c); err != nil || c.Session != "" || c.AdminSession == "" {
		t.Fatal("admin did not get an isolated session")
	}
	_, err = f.execute(login(password, code))
	expectIdentityError(t, err, "FORBIDDEN")
	var count int
	err = f.pool.QueryRow(ctx, `select count(*) from sessions where actor=$1 and admin and id=$2
		and expires=$3 and not exists(select from admin_rights where actor=$1)`, actor, c.AdminSession, f.now.Add(30*time.Minute)).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal("admin session has incorrect privileges or lifetime")
	}
}
