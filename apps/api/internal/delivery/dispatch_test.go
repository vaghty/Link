package delivery

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestOTPDispatchRecovery(t *testing.T) {
	f := setup(t)
	sends := 0
	f.OTP = fakeSMS(t, func(req *http.Request) (*http.Response, error) {
		sends++
		if req.ParseForm() != nil || req.Form.Get("token") != "00123" {
			t.Fatal("invalid OTP")
		}
		return reply(200, acceptedSMS), nil
	})
	f.OpenOTP = func(id, mobile string, sealed []byte) (string, error) { return "00123", nil }
	for _, tc := range []struct {
		state  string
		expiry time.Duration
		want   string
	}{
		{"queued", time.Minute, "accepted"},
		{"queued", 0, "skipped"},
		{"sending", time.Minute, "unknown"},
	} {
		id := uuid.NewString()
		f.exec(t, `INSERT INTO challenges(id,intent,mobile,browser,expires,otp_state,otp_ciphertext)
   VALUES($1,gen_random_uuid(),'09000000001',gen_random_uuid(),$2,$3,$4)`, id, f.now.Add(tc.expiry), tc.state, []byte{1})
		f.exec(t, `INSERT INTO outbox(id,topic,entity,due,payload) VALUES(gen_random_uuid(),'otp.send',$1,$2,'{}')`, id, f.now)
		f.run(t, true)
		f.run(t, false)
		var state string
		var sent, cleared bool
		err := f.Pool.QueryRow(f.ctx, `SELECT otp_state,sent_at IS NOT NULL,otp_ciphertext IS NULL FROM challenges WHERE id=$1`, id).Scan(&state, &sent, &cleared)
		if err != nil || state != tc.want || sent != (tc.want == "accepted") || !cleared {
			t.Fatalf("OTP result %s sent=%v cleared=%v err=%v", state, sent, cleared, err)
		}
	}
	if sends != 1 {
		t.Fatalf("unexpected dispatch count %d", sends)
	}
}

func TestDeviceRotationDuringDispatch(t *testing.T) {
	f := setup(t)
	session := uuid.NewString()
	f.exec(t, "INSERT INTO sessions(id,actor,expires) VALUES($1,2,greatest(now(),$2::timestamptz)+interval '1 day')", session, f.now)
	key := bytes.Repeat([]byte{1}, 32)
	ids := []string{uuid.NewString(), uuid.NewString()}
	for _, id := range ids {
		token, err := SealToken(key, id, "token")
		if err != nil {
			t.Fatal(err)
		}
		f.exec(t, "INSERT INTO devices(id,session_id,token_ref,token_cipher) VALUES($1,$2,$1::uuid::text,$3)", id, session, token)
	}
	box, err := tokenCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	sends := 0
	push := fakeFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "oauth2.googleapis.com" {
			return reply(200, `{"access_token":"synthetic","token_type":"Bearer","expires_in":3600}`), nil
		}
		sends++
		if sends == 1 {
			f.exec(t, "UPDATE devices SET token_ref='replacement' WHERE id=(SELECT min(id::text)::uuid FROM devices WHERE session_id=$1)", session)
		}
		return reply(404, `{"error":{"details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`), nil
	})
	f.Provider = &providers{pool: f.Pool, fcm: push, tokens: box}
	event := f.emit(t, "booking.done", "booking:2", 2)
	f.run(t, true)
	f.assert(t, event, "inbox", "delivered", 1)
	var count int
	err = f.Pool.QueryRow(f.ctx, "SELECT count(*) FROM deliveries WHERE event=$1 AND failure_code='unregistered'", event).Scan(&count)
	if err != nil || count != 2 {
		t.Fatalf("unregistered reason count=%d err=%v", count, err)
	}
	err = f.Pool.QueryRow(f.ctx, `SELECT count(*) FROM devices WHERE session_id=$1 AND disabled_at IS NULL AND token_ref='replacement'`, session).Scan(&count)
	if err != nil || count != 1 || sends != 2 {
		t.Fatalf("rotation count=%d sends=%d err=%v", count, sends, err)
	}
	err = f.Pool.QueryRow(f.ctx, `SELECT count(*) FROM devices WHERE session_id=$1 AND disabled_at IS NOT NULL AND token_cipher IS NULL`, session).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("stale token cleanup count=%d err=%v", count, err)
	}
}

func TestSharedQuotaDefersWithoutAttempt(t *testing.T) {
	f := setup(t)
	f.Provider = &providers{pool: f.Pool}
	f.exec(t, "INSERT INTO limits(bucket,hits,until_at) VALUES('delivery/sms',10,now()+interval '1 hour')")
	id := f.emit(t, "booking.confirmed", "booking:1", 2)
	f.run(t, true)
	f.assert(t, id, "inbox", "delivered", 1)
	f.assert(t, id, "sms", "queued", 0)
	f.run(t, false)
}
