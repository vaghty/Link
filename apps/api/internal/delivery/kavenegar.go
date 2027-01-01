package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Kavenegar struct {
	key, sender, template string
	http                  *http.Client
}

var (
	mobilePattern   = regexp.MustCompile(`^09[0-9]{9}$`)
	codePattern     = regexp.MustCompile(`^[0-9]{5,8}$`)
	keyPattern      = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	senderPattern   = regexp.MustCompile(`^[0-9]+$`)
	templatePattern = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
)

func providerClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func NewKavenegar(apiKey, sender, template string) (*Kavenegar, error) {
	if !keyPattern.MatchString(apiKey) || !senderPattern.MatchString(sender) || !templatePattern.MatchString(template) {
		return nil, errors.New("invalid Kavenegar configuration")
	}
	return &Kavenegar{apiKey, sender, template, providerClient()}, nil
}

func (k *Kavenegar) SendOTP(ctx context.Context, mobile, code string) error {
	result := k.otp(ctx, mobile, code)
	if result.state == Accepted || result.state == Delivered {
		return nil
	}
	return errors.New("OTP delivery " + string(result.state))
}

func (k *Kavenegar) otp(ctx context.Context, mobile, code string) result {
	if !codePattern.MatchString(code) {
		return result{state: Failed}
	}
	return k.send(ctx, "verify/lookup", url.Values{"token": {code}, "template": {k.template}, "type": {"sms"}}, mobile)
}

func (k *Kavenegar) sms(ctx context.Context, mobile, text string) result {
	return k.send(ctx, "sms/send", url.Values{"sender": {k.sender}, "message": {text}}, mobile)
}

func (k *Kavenegar) send(ctx context.Context, method string, form url.Values, mobile string) result {
	if !mobilePattern.MatchString(mobile) {
		return result{state: Failed}
	}
	form.Set("receptor", mobile)
	endpoint := "https://api.kavenegar.com/v1/" + k.key + "/" + method + ".json"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return result{state: Failed}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := k.http.Do(req)
	if err != nil {
		// The URL contains the API key. Never return raw HTTP errors.
		return result{state: Unknown, code: "transport_unknown"}
	}
	defer response.Body.Close()
	var body struct {
		Return  struct{ Status int } `json:"return"`
		Entries []struct {
			ID     int64 `json:"messageid"`
			Status int
		} `json:"entries"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&body) != nil || response.StatusCode != body.Return.Status {
		return result{state: Unknown}
	}
	switch body.Return.Status {
	case 451:
		return result{state: Retryable, delay: retryAfter(response)}
	case 200:
		if len(body.Entries) != 1 || body.Entries[0].ID <= 0 {
			return result{state: Unknown}
		}
		switch body.Entries[0].Status {
		case 1, 2, 4, 5:
			return result{state: Accepted}
		case 10:
			return result{state: Delivered}
		case 6, 11, 13, 14:
			return result{state: Failed}
		}
	}
	if body.Return.Status >= 400 && body.Return.Status < 500 {
		return result{state: Failed}
	}
	return result{state: Unknown}
}
