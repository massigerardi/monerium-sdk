package monerium

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"
)

// issuePaymentID is the external payment ID the AddOrderPayment tests send.
const issuePaymentID = "7d2c5f0e-1a3b-4c5d-9e6f-0a1b2c3d4e5f"

// issueOrderBody is the POST /orders body of testIssueOrder without an id.
const issueOrderBody = `{"kind":"issue","address":"` + redeemWallet + `",` +
	`"chain":"sepolia","currency":"eur","amount":"4",` +
	`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
	`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}}}`

// issuedOrderBody is a 200 issue order response for listedOrderID, with a
// field the SDK does not know.
const issuedOrderBody = `{"id":"` + listedOrderID + `","kind":"issue","profile":"profile-1",` +
	`"address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"4",` +
	`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
	`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
	`"memo":"Invoice 42","state":"pending",` +
	`"meta":{"placedAt":"2024-07-12T12:02:49.123Z","txHashes":[]},"unknownField":{"nested":true}}`

// wantIssuedOrder is issuedOrderBody decoded.
var wantIssuedOrder = &Order{
	ID: listedOrderID, Kind: OrderKindIssue, Profile: "profile-1",
	Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "4",
	Counterpart: Counterpart{
		Identifier: CounterpartIdentifier{Standard: CounterpartStandardIBAN, IBAN: redeemIBAN},
		Details:    CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
	},
	Memo:  "Invoice 42",
	State: OrderStatePending,
	Meta: OrderMeta{
		PlacedAt: time.Date(2024, time.July, 12, 12, 2, 49, 123_000_000, time.UTC),
		TxHashes: []string{},
	},
}

// testIssueOrder returns the issue order the tests place, with a spaced,
// lower-case payer IBAN.
func testIssueOrder() IssueOrder {
	return IssueOrder{
		Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "4",
		IBAN:    "ee12 7310 1381 5551 2606 6826 02",
		Details: CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
	}
}

// testAddOrderPaymentRequest returns the payment the AddOrderPayment tests
// add.
func testAddOrderPaymentRequest() AddOrderPaymentRequest {
	return AddOrderPaymentRequest{ExternalID: issuePaymentID, Amount: "4", Currency: CurrencyEUR}
}

func TestIssueOrderRequest(t *testing.T) {
	full := testIssueOrder()
	full.Memo = "Invoice 42"
	full.ReferenceNumber = "RF18539007547034"
	full.SupportingDocumentID = "doc-1"
	tests := []struct {
		name  string
		order IssueOrder
		want  string
	}{
		{
			"every field",
			full,
			issueOrderBody[:len(issueOrderBody)-1] +
				`,"memo":"Invoice 42","referenceNumber":"RF18539007547034","supportingDocumentId":"doc-1"}`,
		},
		{"optional fields empty", testIssueOrder(), issueOrderBody},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.order.Request())
			if err != nil {
				t.Fatalf("Marshal error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("body = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestPlaceOrderIssueRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, issuedOrderBody)
	req := testIssueOrder().Request()
	req.ID = listedOrderID
	got, err := client.PlaceOrder(t.Context(), req)
	if err != nil || got.DecodeError != nil {
		t.Fatalf("PlaceOrder error, DecodeError = %v, %v, want nil, nil", err, got.DecodeError)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPost,
		path:          "/orders",
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"id":"` + listedOrderID + `",` + issueOrderBody[1:],
	})
	if got.Order == nil || got.Order.Kind != OrderKindIssue {
		t.Errorf("result Order = %+v, want an issue order", got.Order)
	}
}

func TestAddOrderPaymentRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, issuedOrderBody)
	if _, err := client.AddOrderPayment(t.Context(), listedOrderID, testAddOrderPaymentRequest()); err != nil {
		t.Fatalf("AddOrderPayment error = %v", err)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPost,
		path:          "/orders/" + listedOrderID + "/payments",
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"externalId":"` + issuePaymentID + `","amount":"4","currency":"eur"}`,
	})
}

func TestAddOrderPaymentDecodesOrder(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, issuedOrderBody)
	got, err := client.AddOrderPayment(t.Context(), listedOrderID, testAddOrderPaymentRequest())
	if err != nil {
		t.Fatalf("AddOrderPayment error = %v", err)
	}
	if !reflect.DeepEqual(got, wantIssuedOrder) {
		t.Errorf("AddOrderPayment = %+v, want %+v", got, wantIssuedOrder)
	}
}

func TestAddOrderPaymentEmptyID(t *testing.T) {
	const want = "monerium: AddOrderPayment needs an order ID"
	for _, orderID := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.AddOrderPayment(t.Context(), orderID, testAddOrderPaymentRequest())
		assertNilOrder(t, got)
		if err == nil || err.Error() != want {
			t.Errorf("AddOrderPayment(%q) error = %v, want %q", orderID, err, want)
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("AddOrderPayment(%q) sent %d requests, want 0", orderID, calls)
		}
	}
}

func TestAddOrderPaymentEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, issuedOrderBody)
	if _, err := client.AddOrderPayment(t.Context(), "../auth/context", testAddOrderPaymentRequest()); err != nil {
		t.Fatalf("AddOrderPayment error = %v", err)
	}

	if got, want := (<-captured).url.EscapedPath(), "/orders/..%2Fauth%2Fcontext/payments"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestAddOrderPaymentErrors(t *testing.T) {
	t.Run("400 matches ErrValidation", func(t *testing.T) {
		body := `{"code":400,"status":"Bad Request","message":"Payment already added"}`
		client, _ := startCaptureClient(t, http.StatusBadRequest, body)

		got, err := client.AddOrderPayment(t.Context(), listedOrderID, testAddOrderPaymentRequest())
		assertNilOrder(t, got)
		if !errors.Is(err, ErrValidation) {
			t.Errorf("error = %v, want one matching ErrValidation", err)
		}
	})

	t.Run("403 missing scope", func(t *testing.T) {
		body := `{"code":403,"status":"Forbidden","message":"Missing scope order.create.issue"}`
		client, _ := startCaptureClient(t, http.StatusForbidden, body)

		got, err := client.AddOrderPayment(t.Context(), listedOrderID, testAddOrderPaymentRequest())
		assertNilOrder(t, got)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
			t.Errorf("error = %v, want an *APIError with status 403", err)
		}
	})

	t.Run("503 sent once", func(t *testing.T) {
		srv, requests := startStatusServer(t, http.StatusServiceUnavailable)
		client := newServerClient(t, srv.URL)

		got, err := client.AddOrderPayment(t.Context(), listedOrderID, testAddOrderPaymentRequest())
		assertNilOrder(t, got)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("error = %v, want an *APIError with status 503", err)
		}
		assertCount(t, "requests", requests, 1)
	})
}
