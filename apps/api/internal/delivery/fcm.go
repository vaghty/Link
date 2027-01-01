package delivery

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
)

type result struct {
	state        Outcome
	delay        time.Duration
	invalidToken bool
	code         string
}

func retryAfter(response *http.Response) time.Duration {
	value := response.Header.Get("Retry-After")
	if seconds, err := strconv.ParseInt(value, 10, 32); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if until, err := http.ParseTime(value); err == nil {
		return time.Until(until)
	}
	return 0
}

type fcm struct {
	project     string
	http        *http.Client
	credentials jwt.Config
	mu          sync.Mutex
	token       *oauth2.Token
}

var projectPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,62}$`)

func newFCM(raw []byte) (*fcm, error) {
	var account struct {
		Type    string `json:"type"`
		Project string `json:"project_id"`
		Email   string `json:"client_email"`
		Key     string `json:"private_key"`
		KeyID   string `json:"private_key_id"`
	}
	invalid := errors.New("invalid FCM service account")
	if json.Unmarshal(raw, &account) != nil || account.Type != "service_account" || !projectPattern.MatchString(account.Project) || account.Email == "" {
		return nil, invalid
	}
	block, _ := pem.Decode([]byte(account.Key))
	if block == nil {
		return nil, invalid
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	key, ok := parsed.(*rsa.PrivateKey)
	if err != nil || !ok || key.N.BitLen() < 2048 || key.Validate() != nil {
		return nil, invalid
	}
	return &fcm{project: account.Project, http: providerClient(), credentials: jwt.Config{
		Email: account.Email, PrivateKey: []byte(account.Key), PrivateKeyID: account.KeyID,
		TokenURL: "https://oauth2.googleapis.com/token",
		Scopes:   []string{"https://www.googleapis.com/auth/firebase.messaging"},
	}}, nil
}

func (f *fcm) accessToken(ctx context.Context) (*oauth2.Token, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, f.http)
	token, err := oauth2.ReuseTokenSource(f.token, f.credentials.TokenSource(ctx)).Token()
	if err == nil {
		f.token = token
	}
	return token, err
}

func (f *fcm) push(ctx context.Context, device string, m Message) result {
	token, err := f.accessToken(ctx)
	if err != nil {
		// A failed token exchange never submits the message.
		return result{state: Retryable, code: "transport_unknown"}
	}
	payload, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":   device,
		"data":    map[string]string{"event": m.Event, "title": m.Title, "path": m.Path},
		"webpush": map[string]any{"headers": map[string]string{"TTL": "300"}},
	}})
	if err != nil {
		return result{state: Failed}
	}
	endpoint := "https://fcm.googleapis.com/v1/projects/" + f.project + "/messages:send"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return result{state: Failed}
	}
	req.Header.Set("Content-Type", "application/json")
	token.SetAuthHeader(req)
	response, err := f.http.Do(req)
	if err != nil {
		return result{state: Unknown, code: "transport_unknown"}
	}
	defer response.Body.Close()
	var body struct {
		Name  string
		Error struct {
			Details []struct {
				Type      string `json:"@type"`
				ErrorCode string
			}
		}
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&body) != nil {
		return result{state: Unknown}
	}
	switch response.StatusCode {
	case 200:
		if body.Name != "" {
			return result{state: Accepted}
		}
	case 404:
		for _, detail := range body.Error.Details {
			if detail.Type == "type.googleapis.com/google.firebase.fcm.v1.FcmError" && detail.ErrorCode == "UNREGISTERED" {
				return result{state: Failed, invalidToken: true}
			}
		}
		return result{state: Failed}
	case 429, 503:
		return result{state: Retryable, delay: retryAfter(response)}
	case 400, 401, 403:
		return result{state: Failed}
	}
	return result{state: Unknown}
}
