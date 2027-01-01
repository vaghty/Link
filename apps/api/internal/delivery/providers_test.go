package delivery

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

const acceptedSMS = `{"return":{"status":200},"entries":[{"messageid":1,"status":1}]}`

func fakeSMS(t *testing.T, fn transport) *Kavenegar {
	t.Helper()
	k, err := NewKavenegar("fakekey", "100000", "testotp")
	if err != nil {
		t.Fatal(err)
	}
	k.http.Transport = fn
	return k
}

func TestKavenegarTransport(t *testing.T) {
	ctx := context.Background()
	mobile := "09000000001"
	sms := fakeSMS(t, func(req *http.Request) (*http.Response, error) {
		if req.Method != "POST" || req.URL.RawQuery != "" || req.URL.Host != "api.kavenegar.com" || req.ParseForm() != nil || req.Form.Get("receptor") != mobile {
			t.Fatal("unexpected SMS request")
		}
		switch req.URL.Path {
		case "/v1/fakekey/verify/lookup.json":
			if req.Form.Get("token") != "00123" || req.Form.Get("template") != "testotp" || req.Form.Get("message") != "" {
				t.Fatal("invalid OTP form")
			}
		case "/v1/fakekey/sms/send.json":
			if req.Form.Get("sender") != "100000" || req.Form.Get("message") != "نوبت ثبت شد" || req.Form.Get("token") != "" {
				t.Fatal("invalid transactional form")
			}
		default:
			t.Fatal("unexpected route")
		}
		return reply(200, acceptedSMS), nil
	})
	if err := sms.SendOTP(ctx, mobile, "00123"); err != nil {
		t.Fatal(err)
	}
	if got := sms.sms(ctx, mobile, "نوبت ثبت شد").state; got != Accepted {
		t.Fatal(got)
	}
	if sms.SendOTP(ctx, "test:owner", "00123") == nil {
		t.Fatal("accepted synthetic recipient")
	}
	for _, tc := range []struct {
		status int
		body   string
		want   Outcome
	}{
		{200, `{"return":{"status":200},"entries":[{"messageid":1,"status":10}]}`, Delivered},
		{200, `{"return":{"status":200},"entries":[{"messageid":1,"status":14}]}`, Failed},
		{200, `{"return":{"status":200},"entries":[]}`, Unknown},
		{451, `{"return":{"status":451}}`, Retryable},
		{429, `{"return":{"status":429}}`, Failed},
		{503, "", Unknown},
	} {
		sms.http.Transport = transport(func(*http.Request) (*http.Response, error) { return reply(tc.status, tc.body), nil })
		if got := sms.otp(ctx, mobile, "00123").state; got != tc.want {
			t.Errorf("HTTP %d: %s", tc.status, got)
		}
	}
	sms.http.Transport = transport(func(*http.Request) (*http.Response, error) { return nil, errors.New("fakekey") })
	if err := sms.SendOTP(ctx, mobile, "00123"); err == nil || strings.Contains(err.Error(), "fakekey") {
		t.Fatal("unsafe transport error")
	}
}

func TestTokenBinding(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	device := uuid.NewString()
	sealed, err := SealToken(key, device, "device-token")
	if err != nil {
		t.Fatal(err)
	}
	box, err := tokenCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	p := providers{tokens: box}
	raw, err := p.openToken(device, sealed)
	if err != nil || raw != "device-token" {
		t.Fatal("token round trip")
	}
	if _, err = p.openToken(uuid.NewString(), sealed); err == nil {
		t.Fatal("device substitution")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err = p.openToken(device, sealed); err == nil {
		t.Fatal("accepted tampering")
	}
}

func fakeFCM(t *testing.T, fn transport) *fcm {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]string{
		"type": "service_account", "project_id": "synthetic", "client_email": "test@example.invalid",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri":   "https://example.invalid",
	})
	if err != nil {
		t.Fatal(err)
	}
	f, err := newFCM(data)
	if err != nil {
		t.Fatal(err)
	}
	f.http.Transport = fn
	return f
}

func TestFCMTransport(t *testing.T) {
	calls := 0
	f := fakeFCM(t, func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "oauth2.googleapis.com" {
			calls++
			return reply(200, `{"access_token":"synthetic","token_type":"Bearer","expires_in":3600}`), nil
		}
		if req.URL.String() != "https://fcm.googleapis.com/v1/projects/synthetic/messages:send" || req.Header.Get("Authorization") != "Bearer synthetic" {
			t.Fatal("incorrect FCM address or authorization")
		}
		var envelope struct {
			Message struct {
				Token string
				Data  map[string]string
			}
		}
		if json.NewDecoder(req.Body).Decode(&envelope) != nil || envelope.Message.Token != "token" || len(envelope.Message.Data) != 3 || envelope.Message.Data["path"] != "/appointments/1" {
			t.Fatal("invalid push payload")
		}
		return reply(200, `{"name":"projects/synthetic/messages/1"}`), nil
	})
	for range 2 {
		if got := f.push(context.Background(), "token", Message{Path: "/appointments/1"}); got.state != Accepted {
			t.Fatal(got)
		}
	}
	if calls != 1 {
		t.Fatal("token was not cached")
	}
	f.http.Transport = transport(func(*http.Request) (*http.Response, error) {
		response := reply(429, `{"error":{"status":"RESOURCE_EXHAUSTED"}}`)
		response.Header.Set("Retry-After", "120")
		return response, nil
	})
	if got := f.push(context.Background(), "token", Message{}); got.state != Retryable || got.delay != 2*time.Minute {
		t.Fatal(got)
	}
	f.http.Transport = transport(func(*http.Request) (*http.Response, error) {
		return reply(404, `{"error":{"status":"NOT_FOUND"}}`), nil
	})
	if got := f.push(context.Background(), "token", Message{}); got.invalidToken {
		t.Fatal("deleted device on unrelated 404")
	}
}
