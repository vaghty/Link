package billing

import (
	"context"
	"errors"
	"time"
)

// Attempt contains the immutable facts the server must match before granting.
// ProviderID is a private authority/token. It is never sourced from a callback.
type Attempt struct {
	OrderID, ID, Gateway, ProviderID string
	Rial                             int64
}

type Checkout struct{ ProviderID, Redirect string }

type Settlement struct {
	Attempt
	Ref        string
	VerifiedAt time.Time
}

var (
	ErrPending     = errors.New("payment pending")
	ErrUnavailable = errors.New("gateway unavailable")
	ErrMismatch    = errors.New("payment mismatch")
	ErrRejected    = errors.New("payment rejected")
)

// A successful Inquiry must yield the same proof as Verify. A bare "paid"
// status without a receipt is not a valid Settlement.
type PaymentGateway interface {
	Create(context.Context, Attempt) (Checkout, error)
	Verify(context.Context, Attempt) (Settlement, error)
	Inquiry(context.Context, Attempt) (Settlement, error)
}

type synthetic struct{ name string }

// SyntheticGateways is for isolated local fixtures only. An unrecognized
// attempt, including a real authority, cannot be settled by this adapter.
func SyntheticGateways() map[string]PaymentGateway {
	return map[string]PaymentGateway{"vandar": synthetic{"vandar"}, "zarinpal": synthetic{"zarinpal"}}
}

func (g synthetic) token(a Attempt) string { return "local-" + g.name + "-" + a.ID }
func (g synthetic) Create(_ context.Context, a Attempt) (Checkout, error) {
	if a.Gateway != g.name {
		return Checkout{}, ErrMismatch
	}
	return Checkout{ProviderID: g.token(a)}, nil
}

func (g synthetic) Verify(_ context.Context, a Attempt) (Settlement, error) {
	if a.Gateway != g.name || a.ProviderID != g.token(a) {
		return Settlement{}, ErrMismatch
	}
	return Settlement{Attempt: a, Ref: "local-receipt-" + a.ID}, nil
}
func (g synthetic) Inquiry(ctx context.Context, a Attempt) (Settlement, error) {
	return g.Verify(ctx, a)
}
