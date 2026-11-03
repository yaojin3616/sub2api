//go:build unit

package provider

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

// Pin the production event version independently of the SDK constant so an SDK
// downgrade cannot silently turn this regression test into an older fixture.
func TestStripeEndiveWebhook(t *testing.T) {
	const secret = "whsec_local_test_only"
	for _, tc := range []struct {
		name, eventType, version, currency, wantStatus string
		wantAmount                                     float64
		amount                                         int64
		tampered, expired, wantError                   bool
	}{
		{name: "success", eventType: stripeEventPaymentSuccess, version: "2026-10-28.endive", currency: "usd", amount: 1234, wantAmount: 12.34, wantStatus: payment.ProviderStatusSuccess},
		{name: "failed", eventType: stripeEventPaymentFailed, version: "2026-10-28.endive", currency: "cny", amount: 1234, wantAmount: 12.34, wantStatus: payment.ProviderStatusFailed},
		{name: "zero decimal currency", eventType: stripeEventPaymentSuccess, version: "2026-10-28.endive", currency: "jpy", amount: 1234, wantAmount: 1234, wantStatus: payment.ProviderStatusSuccess},
		{name: "tampered body", eventType: stripeEventPaymentSuccess, version: "2026-10-28.endive", currency: "usd", amount: 1234, tampered: true, wantError: true},
		{name: "expired signature", eventType: stripeEventPaymentSuccess, version: "2026-10-28.endive", currency: "usd", amount: 1234, expired: true, wantError: true},
		{name: "different release train", eventType: stripeEventPaymentSuccess, version: "2026-03-25.dahlia", currency: "usd", amount: 1234, wantError: true},
		{name: "unrelated event", eventType: "customer.created", version: "2026-10-28.endive", currency: "usd", amount: 1234},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"id":"evt_test","object":"event","api_version":%q,"type":%q,"data":{"object":{"id":"pi_test","object":"payment_intent","amount":%d,"currency":%q,"metadata":{"orderId":"order_test"}}}}`, tc.version, tc.eventType, tc.amount, tc.currency)
			timestamp := time.Now()
			if tc.expired {
				timestamp = timestamp.Add(-10 * time.Minute)
			}
			signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: []byte(body), Secret: secret, Timestamp: timestamp})
			if tc.tampered {
				body += " "
			}
			p, err := NewStripe("test", map[string]string{"secretKey": "sk_test_local", "webhookSecret": secret})
			require.NoError(t, err)
			n, err := p.VerifyNotification(context.Background(), body, map[string]string{"stripe-signature": signed.Header})
			if tc.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tc.wantStatus == "" {
				require.Nil(t, n)
				return
			}
			require.Equal(t, "pi_test", n.TradeNo)
			require.Equal(t, "order_test", n.OrderID)
			require.Equal(t, tc.wantAmount, n.Amount)
			require.Equal(t, tc.wantStatus, n.Status)
			require.Equal(t, strings.ToUpper(tc.currency), n.Metadata["currency"])
			require.Equal(t, body, n.RawData)
		})
	}
}

// Exercise the actual SDK HTTP encoding/decoding rather than mocking its methods.
func TestStripePaymentLifecycleHTTP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "2026-10-28.endive", r.Header.Get("Stripe-Version"))
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/payment_intents":
			require.NoError(t, r.ParseForm())
			require.Equal(t, "1234", r.Form.Get("amount"))
			require.Equal(t, "cny", r.Form.Get("currency"))
			require.Equal(t, "order_test", r.Form.Get("metadata[orderId]"))
			require.Contains(t, r.Form["allowed_payment_method_types[0]"], "card")
			require.Equal(t, "web", r.Form.Get("payment_method_options[wechat_pay][client]"))
			require.Equal(t, "pi-order_test", r.Header.Get("Idempotency-Key"))
			fmt.Fprint(w, `{"id":"pi_test","object":"payment_intent","client_secret":"pi_test_secret_local"}`)
		case "GET /v1/payment_intents/pi_test":
			fmt.Fprint(w, `{"id":"pi_test","object":"payment_intent","amount":1234,"currency":"cny","status":"succeeded"}`)
		case "POST /v1/payment_intents/pi_test/cancel":
			fmt.Fprint(w, `{"id":"pi_test","object":"payment_intent","status":"canceled"}`)
		case "POST /v1/refunds":
			require.NoError(t, r.ParseForm())
			require.Equal(t, "1234", r.Form.Get("amount"))
			require.Equal(t, "pi_test", r.Form.Get("payment_intent"))
			require.Equal(t, "re-order_test-1234", r.Header.Get("Idempotency-Key"))
			fmt.Fprint(w, `{"id":"re_test","object":"refund","status":"succeeded"}`)
		case "GET /v1/refunds/re_test":
			fmt.Fprint(w, `{"id":"re_test","object":"refund","status":"succeeded"}`)
		case "GET /v1/refunds":
			require.Equal(t, "pi_test", r.URL.Query().Get("payment_intent"))
			fmt.Fprint(w, `{"object":"list","data":[{"id":"re_test","object":"refund","status":"succeeded"}],"has_more":false}`)
		default:
			t.Errorf("unexpected Stripe request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{URL: stripe.String(server.URL), HTTPClient: server.Client(), MaxNetworkRetries: stripe.Int64(0)})
	p := &Stripe{config: map[string]string{"currency": "CNY"}, initialized: true, sc: stripe.NewClient("sk_test_local", stripe.WithBackends(&stripe.Backends{API: backend}))}
	ctx := context.Background()
	created, err := p.CreatePayment(ctx, payment.CreatePaymentRequest{OrderID: "order_test", Amount: "12.34", InstanceSubMethods: "card,wxpay"})
	require.NoError(t, err)
	require.Equal(t, "pi_test", created.TradeNo)
	require.Equal(t, "pi_test_secret_local", created.ClientSecret)
	order, err := p.QueryOrder(ctx, created.TradeNo)
	require.NoError(t, err)
	require.Equal(t, payment.ProviderStatusPaid, order.Status)
	require.Equal(t, 12.34, order.Amount)
	refunded, err := p.Refund(ctx, payment.RefundRequest{TradeNo: created.TradeNo, OrderID: "order_test", Amount: "12.34"})
	require.NoError(t, err)
	require.Equal(t, payment.ProviderStatusSuccess, refunded.Status)
	for _, req := range []payment.RefundQueryRequest{{RefundID: refunded.RefundID}, {TradeNo: created.TradeNo}} {
		result, err := p.QueryRefund(ctx, req)
		require.NoError(t, err)
		require.Equal(t, "re_test", result.RefundID)
		require.Equal(t, payment.ProviderStatusSuccess, result.Status)
	}
	require.NoError(t, p.CancelPayment(ctx, created.TradeNo))
}

type stripeRefundBackend struct {
	params []*stripe.RefundCreateParams
}

func (b *stripeRefundBackend) Call(_ string, _ string, _ string, params stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	b.params = append(b.params, params.(*stripe.RefundCreateParams))
	refund := v.(*stripe.Refund)
	refund.ID = "re_123"
	refund.Status = stripe.RefundStatusSucceeded
	return nil
}

func (*stripeRefundBackend) CallStreaming(string, string, string, stripe.ParamsContainer, stripe.StreamingLastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) CallRaw(string, string, string, []byte, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) CallMultipart(string, string, string, string, *bytes.Buffer, *stripe.Params, stripe.LastResponseSetter) error {
	return nil
}

func (*stripeRefundBackend) SetMaxNetworkRetries(int64) {}

func TestStripeRefundUsesStableAmountSpecificIdempotencyKey(t *testing.T) {
	backend := &stripeRefundBackend{}
	client := stripe.NewClient("sk_test", stripe.WithBackends(&stripe.Backends{API: backend}))
	provider := &Stripe{
		config:      map[string]string{"currency": "CNY"},
		initialized: true,
		sc:          client,
	}

	refund := func(amount string) {
		_, err := provider.Refund(context.Background(), payment.RefundRequest{
			TradeNo: "pi_123",
			OrderID: "sub2_order_456",
			Amount:  amount,
		})
		require.NoError(t, err)
	}

	refund("12.34")
	refund("12.34")
	refund("12.35")

	require.Len(t, backend.params, 3)
	require.Equal(t, int64(1234), *backend.params[0].Amount)
	require.Equal(t, "re-sub2_order_456-1234", *backend.params[0].IdempotencyKey)
	require.Equal(t, backend.params[0].IdempotencyKey, backend.params[1].IdempotencyKey)
	require.Equal(t, int64(1235), *backend.params[2].Amount)
	require.Equal(t, "re-sub2_order_456-1235", *backend.params[2].IdempotencyKey)
	require.NotEqual(t, *backend.params[0].IdempotencyKey, *backend.params[2].IdempotencyKey)
}
