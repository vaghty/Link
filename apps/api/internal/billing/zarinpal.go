package billing

import (
	"context"
	"encoding/json"
	"strconv"
)

type zarinpal struct {
	remote
	merchant string
}

const zarinpalAPI = "https://payment.zarinpal.com/pg/v4/payment/"

type zarinpalResponse struct {
	Data struct {
		Code              int
		Authority, Status string
		Amount            *int64
		RefID             int64  `json:"ref_id"`
		OrderID           string `json:"order_id"`
	}
	Errors json.RawMessage
}

func (r zarinpalResponse) errorCode() int {
	var failure struct{ Code int }
	if json.Unmarshal(r.Errors, &failure) != nil {
		return 0
	}
	return failure.Code
}

func (g zarinpal) Create(ctx context.Context, a Attempt) (Checkout, error) {
	if !validAttempt(a, "zarinpal", true) {
		return Checkout{}, ErrMismatch
	}
	var reply zarinpalResponse
	err := g.post(ctx, zarinpalAPI+"request.json", map[string]any{
		"merchant_id": g.merchant, "amount": a.Rial, "currency": "IRR", "callback_url": g.callback,
		"description": "اشتراک وقتی لینک", "metadata": map[string]string{"order_id": a.OrderID},
	}, &reply)
	if (err == nil || err == errProviderResponse) && reply.errorCode() < 0 && reply.Data.Authority == "" {
		return Checkout{}, ErrRejected
	}
	token := reply.Data.Authority
	if err != nil || reply.Data.Code != 100 || !validZarinpal(token) {
		return Checkout{}, ErrUnavailable
	}
	return Checkout{token, "https://payment.zarinpal.com/pg/StartPay/" + token}, nil
}

func validZarinpal(token string) bool {
	return len(token) == 36 && token[0] == 'A' && authority.MatchString(token)
}

func (g zarinpal) Verify(ctx context.Context, a Attempt) (Settlement, error) {
	if !validAttempt(a, "zarinpal", false) || !validZarinpal(a.ProviderID) {
		return Settlement{}, ErrMismatch
	}
	var reply zarinpalResponse
	err := g.post(ctx, zarinpalAPI+"verify.json", map[string]any{
		"merchant_id": g.merchant, "authority": a.ProviderID, "amount": a.Rial,
	}, &reply)
	if (err == nil || err == errProviderResponse) && reply.errorCode() == -50 {
		return Settlement{}, ErrMismatch
	}
	if err != nil || reply.Data.Code != 100 && reply.Data.Code != 101 || reply.Data.RefID <= 0 {
		return Settlement{}, ErrUnavailable
	}
	if reply.Data.Amount != nil && *reply.Data.Amount != a.Rial || reply.Data.Authority != "" && reply.Data.Authority != a.ProviderID || reply.Data.OrderID != "" && reply.Data.OrderID != a.OrderID {
		return Settlement{}, ErrMismatch
	}
	// Verify binds the stored authority to the submitted amount. Code 101
	// recovers a previous confirmation only when its receipt is present.
	return Settlement{Attempt: a, Ref: strconv.FormatInt(reply.Data.RefID, 10)}, nil
}

func (g zarinpal) Inquiry(ctx context.Context, a Attempt) (Settlement, error) {
	if !validAttempt(a, "zarinpal", false) || !validZarinpal(a.ProviderID) {
		return Settlement{}, ErrMismatch
	}
	var reply zarinpalResponse
	if err := g.post(ctx, zarinpalAPI+"inquiry.json", map[string]string{"merchant_id": g.merchant, "authority": a.ProviderID}, &reply); err != nil || reply.Data.Code != 100 {
		return Settlement{}, ErrUnavailable
	}
	switch reply.Data.Status {
	case "PAID", "VERIFIED":
		return g.Verify(ctx, a)
	case "FAILED":
		return Settlement{}, ErrRejected
	default:
		return Settlement{}, ErrPending
	}
}
