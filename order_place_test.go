package monerium

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"
	"time"
)

// placeOrderID is the caller-chosen order ID the PlaceOrder tests send.
const placeOrderID = "1f9b8a2e-3c4d-4e5f-8a6b-7c8d9e0f1a2b"

// uuidV4Pattern matches a lowercase UUIDv4.
var uuidV4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// placedOrderBody is a 200 POST /orders response for placeOrderID, with a
// field the SDK does not know.
const placedOrderBody = `{"id":"` + placeOrderID + `","kind":"redeem","profile":"profile-1",` +
	`"address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1.23",` +
	`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
	`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
	`"memo":"Invoice 42","state":"placed",` +
	`"meta":{"placedAt":"2024-07-12T12:02:49.123Z","txHashes":[]},"unknownField":{"nested":true}}`

// testRedeemOrder returns the redeem order the PlaceOrder tests place.
func testRedeemOrder() RedeemOrder {
	return RedeemOrder{
		Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "1.23",
		IBAN:    redeemIBAN,
		Details: CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
		At:      redeemAt,
	}
}

// sentOrderID returns the id in the JSON body of got.
func sentOrderID(t *testing.T, got capturedRequest) string {
	t.Helper()
	var body struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(got.body), &body); err != nil {
		t.Fatalf("body %q is not JSON: %v", got.body, err)
	}
	return body.ID
}

// startOrderServer starts a server that answers every request with status
// and responseBody, and returns a client for it plus a function that lists
// the id of every request body received.
func startOrderServer(t *testing.T, status int, responseBody string) (*Client, func() []string) {
	t.Helper()
	return startOrderServerFunc(t, func(string) (int, string) { return status, responseBody })
}

// startOrderServerFunc is startOrderServer with each response built by
// respond from the id of the request body.
func startOrderServerFunc(t *testing.T, respond func(id string) (int, string)) (*Client, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var ids []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request body error = %v", err)
		}
		mu.Lock()
		ids = append(ids, body.ID)
		mu.Unlock()
		status, responseBody := respond(body.ID)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBody)
	}))
	t.Cleanup(srv.Close)
	sent := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), ids...)
	}
	return newServerClient(t, srv.URL, WithTokenSource(staticSource(captureToken))), sent
}

func TestPlaceOrderRequestShape(t *testing.T) {
	crossChain := CrossChainOrder{
		Address: redeemWallet, Chain: ChainGnosis, Currency: CurrencyEUR, Amount: "1.23",
		ToAddress: crossChainRecipient, ToChain: ChainEthereum,
		At: redeemAt,
	}
	tests := []struct {
		name string
		req  PlaceOrderRequest
		body string
	}{
		{
			"redeem",
			testRedeemOrder().Request("0xsig"),
			`{"id":"1f9b8a2e-3c4d-4e5f-8a6b-7c8d9e0f1a2b","kind":"redeem","address":"` + redeemWallet + `",` +
				`"chain":"sepolia","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
				`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
				`"message":"Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z","signature":"0xsig"}`,
		},
		{
			"cross-chain",
			crossChain.Request("0xsig"),
			`{"id":"1f9b8a2e-3c4d-4e5f-8a6b-7c8d9e0f1a2b","kind":"redeem","address":"` + redeemWallet + `",` +
				`"chain":"gnosis","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"chain","address":"0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760","chain":"ethereum"}},` +
				`"message":"Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z",` +
				`"signature":"0xsig"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusOK, placedOrderBody)
			req := tt.req
			req.ID = placeOrderID
			got, err := client.PlaceOrder(t.Context(), req)
			if err != nil {
				t.Fatalf("PlaceOrder error = %v", err)
			}
			if got.ID != placeOrderID {
				t.Errorf("result ID = %q, want %q", got.ID, placeOrderID)
			}

			assertRequest(t, <-captured, wantRequest{
				method:        http.MethodPost,
				path:          "/orders",
				query:         nil,
				authorization: "Bearer " + captureToken,
				contentType:   "application/json",
				body:          tt.body,
			})
		})
	}
}

func TestPlaceOrderGeneratesID(t *testing.T) {
	client, sent := startEchoOrderServer(t)
	for i := range 2 {
		got, err := client.PlaceOrder(t.Context(), testRedeemOrder().Request("0xsig"))
		if err != nil || got.DecodeError != nil {
			t.Fatalf("PlaceOrder error, DecodeError = %v, %v, want nil, nil", err, got.DecodeError)
		}
		id := sent()[i]
		if !uuidV4Pattern.MatchString(id) {
			t.Errorf("sent id = %q, want a lowercase UUIDv4", id)
		}
		if got.ID != id || got.Order == nil || got.Order.ID != id {
			t.Errorf("result ID, Order = %q, %+v, want the sent id %q in both", got.ID, got.Order, id)
		}
	}
	if ids := sent(); ids[0] == ids[1] {
		t.Errorf("two calls sent the same id %q, want different ids", ids[0])
	}
}

func TestPlaceOrderStatus(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantPending bool
	}{
		{"200 placed", http.StatusOK, placedOrderBody, false},
		{"202 pending", http.StatusAccepted, `{"code":202,"status":"Accepted"}`, true},
		{"202 empty body", http.StatusAccepted, "", true},
		{"202 not JSON", http.StatusAccepted, "<html>Accepted</html>", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, tt.status, tt.body)
			req := testRedeemOrder().Request("0xsig")
			req.ID = placeOrderID
			got, err := client.PlaceOrder(t.Context(), req)
			if err != nil {
				t.Fatalf("PlaceOrder error = %v", err)
			}
			if sent := sentOrderID(t, <-captured); got.ID != sent {
				t.Errorf("result ID = %q, want the sent id %q", got.ID, sent)
			}
			if got.Pending != tt.wantPending {
				t.Errorf("Pending = %t, want %t", got.Pending, tt.wantPending)
			}
			if tt.wantPending {
				if got.Order != nil {
					t.Errorf("Order = %+v, want nil", got.Order)
				}
				return
			}
			assertPlacedOrder(t, got.Order)
		})
	}
}

// assertPlacedOrder checks that order holds the fields of placedOrderBody.
func assertPlacedOrder(t *testing.T, order *Order) {
	t.Helper()
	if order == nil {
		t.Fatal("Order = nil, want the placed order")
	}
	if order.ID != placeOrderID || order.Kind != OrderKindRedeem || order.State != OrderStatePlaced {
		t.Errorf("Order ID, Kind, State = %q, %q, %q, want %q, redeem, placed",
			order.ID, order.Kind, order.State, placeOrderID)
	}
	if order.Amount != "1.23" || order.Profile != "profile-1" || order.Memo != "Invoice 42" {
		t.Errorf("Order Amount, Profile, Memo = %q, %q, %q, want 1.23, profile-1, Invoice 42",
			order.Amount, order.Profile, order.Memo)
	}
	if order.Counterpart.Identifier.IBAN != redeemIBAN || order.Counterpart.Details.FirstName != "Jane" {
		t.Errorf("Order Counterpart = %+v, want IBAN %s and first name Jane", order.Counterpart, redeemIBAN)
	}
	wantPlacedAt := time.Date(2024, time.July, 12, 12, 2, 49, 123_000_000, time.UTC)
	if !order.Meta.PlacedAt.Equal(wantPlacedAt) {
		t.Errorf("Meta.PlacedAt = %v, want %v", order.Meta.PlacedAt, wantPlacedAt)
	}
	if !order.Meta.ProcessedAt.IsZero() {
		t.Errorf("Meta.ProcessedAt = %v, want zero", order.Meta.ProcessedAt)
	}
}

func TestPlaceOrderAPIError(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{"400", http.StatusBadRequest},
		{"500", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, sent := startOrderServer(t, tt.status, `{"code":0,"status":"Error","message":"failed"}`)
			got, err := client.PlaceOrder(t.Context(), testRedeemOrder().Request("0xsig"))
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tt.status {
				t.Fatalf("error = %v, want an *APIError with status %d", err, tt.status)
			}
			ids := sent()
			if len(ids) != 1 {
				t.Fatalf("requests = %d, want 1", len(ids))
			}
			if got.ID != ids[0] || got.ID == "" {
				t.Errorf("result ID = %q, want the sent id %q", got.ID, ids[0])
			}
			if got.Order != nil || got.Pending {
				t.Errorf("result = %+v, want no Order and not Pending", got)
			}
		})
	}
}

func TestPlaceOrderCanceledContext(t *testing.T) {
	client, _ := startOrderServer(t, http.StatusOK, placedOrderBody)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := client.PlaceOrder(ctx, testRedeemOrder().Request("0xsig"))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if !uuidV4Pattern.MatchString(got.ID) {
		t.Errorf("result ID = %q, want the generated UUIDv4", got.ID)
	}
}
