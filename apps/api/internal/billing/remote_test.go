package billing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const merchantFixture = "00000000-0000-4000-8000-000000000001"
const originFixture = "https://owner.example.test"
const zToken = "A0000000000000000000000000000wwOGYpd"

type responseFixture struct {
	endpoint, body string
	status         int
}

type transportFixture struct {
	t         *testing.T
	responses []responseFixture
	requests  []map[string]any
}

func (f *transportFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	f.t.Helper()
	if len(f.responses) == 0 {
		f.t.Fatal("unexpected provider request")
	}
	response := f.responses[0]
	f.responses = f.responses[1:]
	if r.Method != http.MethodPost || r.URL.String() != response.endpoint || r.Header.Get("Content-Type") != "application/json" {
		f.t.Fatal("incorrect provider endpoint")
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		f.t.Fatal(err)
	}
	f.requests = append(f.requests, payload)
	if response.status == 0 {
		return nil, context.DeadlineExceeded
	}
	return &http.Response{StatusCode: response.status, Body: io.NopCloser(strings.NewReader(response.body)), Header: http.Header{"Location": {"https://unexpected.example.test"}}}, nil
}

func providerFixture(t *testing.T, name string, responses ...responseFixture) (PaymentGateway, *transportFixture) {
	t.Helper()
	gateways, err := RealGateways(originFixture, "test-key", merchantFixture)
	if err != nil {
		t.Fatal(err)
	}
	transport := &transportFixture{t: t, responses: responses}
	switch gateway := gateways[name].(type) {
	case vandar:
		gateway.client.Transport = transport
	case zarinpal:
		gateway.client.Transport = transport
	}
	t.Cleanup(func() {
		if len(transport.responses) > 0 {
			t.Error("missing provider call")
		}
	})
	return gateways[name], transport
}

func TestRealGatewaysRequireCredentialsAndHTTPS(t *testing.T) {
	for _, config := range [][3]string{
		{"http://owner.example.test", "key", merchantFixture}, {originFixture + "/path", "key", merchantFixture},
		{originFixture, "", merchantFixture}, {originFixture, "key", ""}, {originFixture, "key", "invalid"},
	} {
		if gateways, err := RealGateways(config[0], config[1], config[2]); err == nil || gateways != nil {
			t.Fatal("unsafe configuration accepted")
		}
	}
}

func TestVandarCheckoutAndRecovery(t *testing.T) {
	const proof = `"status":1,"amount":"9900000.00","factorNumber":"order","transId":12345678901234567`
	gateway, transport := providerFixture(t, "vandar",
		responseFixture{vandarAPI + "send", `{"status":1,"token":"token"}`, 200},
		responseFixture{vandarAPI + "transaction", `{` + proof + `,"code":1}`, 200},
		responseFixture{vandarAPI + "verify", `{` + proof + `,"realAmount":9899000}`, 200},
		responseFixture{vandarAPI + "transaction", `{` + proof + `,"code":2}`, 200})
	ctx := context.Background()
	a := Attempt{OrderID: "order", ID: "attempt", Gateway: "vandar", Rial: 9900000}
	checkout, err := gateway.Create(ctx, a)
	if err != nil || checkout.Redirect != "https://ipg.vandar.io/v4/token" {
		t.Fatal(err)
	}
	a.ProviderID = checkout.ProviderID
	first, err := gateway.Verify(ctx, a)
	if err != nil || first.Ref != "12345678901234567" || first.Attempt != a {
		t.Fatal(err)
	}
	recovered, err := gateway.Inquiry(ctx, a)
	if err != nil || recovered != first {
		t.Fatal(err)
	}
	expected := map[string]any{"api_key": "test-key", "amount": float64(a.Rial), "callback_url": originFixture + "/callbacks/vandar", "factorNumber": "order"}
	if !reflect.DeepEqual(transport.requests[0], expected) {
		t.Fatal("incorrect checkout")
	}
	for _, request := range transport.requests[1:] {
		if !reflect.DeepEqual(request, map[string]any{"api_key": "test-key", "token": "token"}) {
			t.Fatal("incorrect authority")
		}
	}
}

func TestZarinpalCheckoutAndRecovery(t *testing.T) {
	gateway, transport := providerFixture(t, "zarinpal",
		responseFixture{zarinpalAPI + "request.json", `{"data":{"code":100,"authority":"` + zToken + `"},"errors":[]}`, 200},
		responseFixture{zarinpalAPI + "verify.json", `{"data":{"code":100,"ref_id":456},"errors":[]}`, 200},
		responseFixture{zarinpalAPI + "inquiry.json", `{"data":{"code":100,"status":"VERIFIED"},"errors":[]}`, 200},
		responseFixture{zarinpalAPI + "verify.json", `{"data":{"code":101,"ref_id":456},"errors":[]}`, 200})
	ctx := context.Background()
	a := Attempt{OrderID: "order", ID: "attempt", Gateway: "zarinpal", Rial: 9900000}
	checkout, err := gateway.Create(ctx, a)
	if err != nil || checkout.Redirect != "https://payment.zarinpal.com/pg/StartPay/"+zToken {
		t.Fatal(err)
	}
	a.ProviderID = checkout.ProviderID
	proof, err := gateway.Verify(ctx, a)
	if err != nil || proof.Ref != "456" || proof.Attempt != a {
		t.Fatal(err)
	}
	recovered, err := gateway.Inquiry(ctx, a)
	if err != nil || recovered != proof {
		t.Fatal(err)
	}
	expected := map[string]any{"merchant_id": merchantFixture, "amount": float64(a.Rial), "currency": "IRR", "callback_url": originFixture + "/callbacks/zarinpal", "description": "اشتراک وقتی لینک", "metadata": map[string]any{"order_id": "order"}}
	if !reflect.DeepEqual(transport.requests[0], expected) {
		t.Fatal("incorrect checkout")
	}
	for i, request := range transport.requests[1:] {
		if request["authority"] != zToken || request["merchant_id"] != merchantFixture || i != 1 && request["amount"] != float64(a.Rial) {
			t.Fatal("incorrect authority or amount")
		}
	}
}

func TestRemoteFailuresNeverGrant(t *testing.T) {
	for _, test := range []struct {
		name, gateway string
		response      responseFixture
		want          error
	}{
		{"timeout", "vandar", responseFixture{vandarAPI + "transaction", "", 0}, ErrUnavailable},
		{"redirect", "vandar", responseFixture{vandarAPI + "transaction", "", 302}, ErrUnavailable},
		{"down", "zarinpal", responseFixture{zarinpalAPI + "inquiry.json", "", 503}, ErrUnavailable},
		{"malformed", "vandar", responseFixture{vandarAPI + "transaction", "{", 200}, ErrUnavailable},
		{"fraction", "vandar", responseFixture{vandarAPI + "transaction", `{"status":1,"code":2,"amount":"9900000.01","factorNumber":"order","transId":42}`, 200}, ErrMismatch},
		{"order", "vandar", responseFixture{vandarAPI + "transaction", `{"status":1,"code":1,"amount":"9900000","factorNumber":"other","transId":42}`, 200}, ErrMismatch},
		{"expired", "vandar", responseFixture{vandarAPI + "transaction", `{"status":1,"code":3}`, 200}, ErrRejected},
		{"failed", "zarinpal", responseFixture{zarinpalAPI + "inquiry.json", `{"data":{"code":100,"status":"FAILED"}}`, 200}, ErrRejected},
		{"in progress", "zarinpal", responseFixture{zarinpalAPI + "inquiry.json", `{"data":{"code":100,"status":"IN_BANK"}}`, 200}, ErrPending},
	} {
		t.Run(test.name, func(t *testing.T) {
			gateway, _ := providerFixture(t, test.gateway, test.response)
			proof, err := gateway.Inquiry(context.Background(), Attempt{OrderID: "order", ID: "attempt", Gateway: test.gateway, Rial: 9900000, ProviderID: zToken})
			if !errors.Is(err, test.want) || proof.Ref != "" {
				t.Fatal(err)
			}
		})
	}
}

func TestZarinpalRequiresMatchingReceipt(t *testing.T) {
	for _, body := range []string{
		`{"errors":{"code":-50}}`, `{"data":{"code":101}}`, `{"data":{"code":100,"amount":990000,"ref_id":123}}`,
	} {
		gateway, _ := providerFixture(t, "zarinpal", responseFixture{zarinpalAPI + "verify.json", body, 200})
		proof, err := gateway.Verify(context.Background(), Attempt{OrderID: "order", ID: "attempt", Gateway: "zarinpal", Rial: 9900000, ProviderID: zToken})
		if err == nil || proof.Ref != "" {
			t.Fatal("unverified receipt")
		}
	}
}
