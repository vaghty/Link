package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type remote struct {
	client   *http.Client
	callback string
}

// RealGateways requires both credentials. Never fall back to synthetic settlement.
func RealGateways(callbackOrigin, vandarKey, zarinpalMerchantID string) (map[string]PaymentGateway, error) {
	origin, err := url.Parse(callbackOrigin)
	merchant, merchantErr := uuid.Parse(zarinpalMerchantID)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil || origin.String() != "https://"+origin.Host ||
		vandarKey == "" || strings.TrimSpace(vandarKey) != vandarKey || merchantErr != nil || merchant == uuid.Nil || len(zarinpalMerchantID) != 36 {
		return nil, errors.New("invalid payment configuration")
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return map[string]PaymentGateway{
		"vandar":   vandar{remote{client, callbackOrigin + "/callbacks/vandar"}, vandarKey},
		"zarinpal": zarinpal{remote{client, callbackOrigin + "/callbacks/zarinpal"}, zarinpalMerchantID},
	}, nil
}

var authority = regexp.MustCompile(`^[A-Za-z0-9_-]{1,512}$`)

func validAttempt(a Attempt, name string, create bool) bool {
	return a.Gateway == name && a.Rial > 0 && a.ID != "" && a.OrderID != "" &&
		(create && a.ProviderID == "" || !create && authority.MatchString(a.ProviderID))
}

func (r remote) post(ctx context.Context, endpoint string, payload, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return ErrUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	// Provider bodies and transport errors may contain credentials or card data.
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || resp.StatusCode < 200 || resp.StatusCode >= 500 || resp.StatusCode/100 == 3 || resp.StatusCode == 429 || json.Unmarshal(data, result) != nil {
		return ErrUnavailable
	}
	if resp.StatusCode/100 != 2 {
		return errProviderResponse
	}
	return nil
}

var errProviderResponse = errors.New("provider returned a client error")
