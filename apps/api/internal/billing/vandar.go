package billing

import (
	"context"
	"strconv"
	"strings"
)

type vandar struct {
	remote
	key string
}

const vandarAPI = "https://ipg.vandar.io/api/v4/"

type vandarResponse struct {
	Status       int
	Token        string
	Code         int
	Amount       string
	FactorNumber string
	TransID      int64
}

func (g vandar) Create(ctx context.Context, a Attempt) (Checkout, error) {
	if !validAttempt(a, "vandar", true) || a.Rial < 1000 {
		return Checkout{}, ErrMismatch
	}
	var reply struct {
		Status *int
		Token  string
	}
	err := g.post(ctx, vandarAPI+"send", map[string]any{
		"api_key": g.key, "amount": a.Rial, "callback_url": g.callback, "factorNumber": a.OrderID,
	}, &reply)
	if reply.Status != nil && *reply.Status == 0 && reply.Token == "" && (err == nil || err == errProviderResponse) {
		return Checkout{}, ErrRejected
	}
	if err != nil || reply.Status == nil || *reply.Status != 1 || !authority.MatchString(reply.Token) {
		return Checkout{}, ErrUnavailable
	}
	return Checkout{reply.Token, "https://ipg.vandar.io/v4/" + reply.Token}, nil
}

func (g vandar) Verify(ctx context.Context, a Attempt) (Settlement, error) {
	return g.Inquiry(ctx, a)
}

func (g vandar) Inquiry(ctx context.Context, a Attempt) (Settlement, error) {
	if !validAttempt(a, "vandar", false) {
		return Settlement{}, ErrMismatch
	}
	request := map[string]string{"api_key": g.key, "token": a.ProviderID}
	var info vandarResponse
	if err := g.post(ctx, vandarAPI+"transaction", request, &info); err != nil || info.Status != 1 {
		return Settlement{}, ErrUnavailable
	}
	switch info.Code {
	case 3, 4:
		return Settlement{}, ErrRejected
	case 1, 2:
	default:
		return Settlement{}, ErrPending
	}
	proof, err := info.proof(a)
	if err != nil || info.Code == 2 {
		return proof, err
	}
	var confirmed vandarResponse
	if err := g.post(ctx, vandarAPI+"verify", request, &confirmed); err != nil || confirmed.Status != 1 {
		return Settlement{}, ErrUnavailable
	}
	verified, err := confirmed.proof(a)
	if err != nil || verified.Ref != proof.Ref {
		return Settlement{}, ErrMismatch
	}
	return verified, nil
}

func (r vandarResponse) proof(a Attempt) (Settlement, error) {
	// The credited balance excludes fees. Match the gross amount exactly in IRR.
	amount := strings.TrimSuffix(r.Amount, ".00")
	if amount != strconv.FormatInt(a.Rial, 10) || r.FactorNumber != a.OrderID || r.TransID <= 0 || r.Token != "" && r.Token != a.ProviderID {
		return Settlement{}, ErrMismatch
	}
	return Settlement{Attempt: a, Ref: strconv.FormatInt(r.TransID, 10)}, nil
}
