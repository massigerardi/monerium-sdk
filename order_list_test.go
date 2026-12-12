package monerium

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	// listedOrderID is the order the GetOrder tests ask for.
	listedOrderID = "e3b0c442-98fc-4c14-9afb-f4c8996fb924"
	// orderProfileID is the profile the order tests filter by.
	orderProfileID = "4f079ef8-6d26-11eb-9bc8-acde48001122"
	// orderTxHash is the transaction hash the order tests filter by.
	orderTxHash = "0x2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e6f708192a3b4c5d6e7f80910"
)

// orderDetailsBody is a GET /orders/{orderId} response for listedOrderID, a
// processed redeem order to an IBAN.
const orderDetailsBody = `{"id":"` + listedOrderID + `","kind":"redeem","profile":"` + orderProfileID + `",` +
	`"address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1.23",` +
	`"counterpart":{"identifier":{"standard":"iban","iban":"` + redeemIBAN + `"},` +
	`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
	`"memo":"Invoice 42","referenceNumber":"RF18539007547034","state":"processed",` +
	`"meta":{"placedAt":"2024-07-12T12:02:49.123Z","processedAt":"2024-07-12T12:05:00Z",` +
	`"txHashes":["` + orderTxHash + `"]}}`

// wantOrderDetails is orderDetailsBody decoded.
var wantOrderDetails = &Order{
	ID:       listedOrderID,
	Kind:     OrderKindRedeem,
	Profile:  orderProfileID,
	Address:  redeemWallet,
	Chain:    ChainSepolia,
	Currency: CurrencyEUR,
	Amount:   "1.23",
	Counterpart: Counterpart{
		Identifier: CounterpartIdentifier{Standard: CounterpartStandardIBAN, IBAN: redeemIBAN},
		Details:    CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
	},
	Memo:            "Invoice 42",
	ReferenceNumber: "RF18539007547034",
	State:           OrderStateProcessed,
	Meta: OrderMeta{
		PlacedAt:    time.Date(2024, time.July, 12, 12, 2, 49, 123_000_000, time.UTC),
		ProcessedAt: time.Date(2024, time.July, 12, 12, 5, 0, 0, time.UTC),
		TxHashes:    []string{orderTxHash},
	},
}

// orderListBody is a GET /orders response with two orders: orderDetailsBody,
// and a cross-chain order with an unknown kind and state, a date-only
// placedAt and an unknown item field. It also has an unknown top-level field.
const orderListBody = `{"orders": [` + orderDetailsBody + `,
	{"id": "order-2", "kind": "bridge", "profile": "` + orderProfileID + `",
	 "address": "0x1111111111111111111111111111111111111111", "chain": "gnosis", "currency": "eur",
	 "amount": "10", "counterpart": {"identifier": {"standard": "chain",
	 "address": "0x2222222222222222222222222222222222222222", "chain": "ethereum"}},
	 "state": "queued", "meta": {"placedAt": "2024-07-13", "txHashes": []}, "fee": "0.01"}
], "cursor": "next"}`

// wantOrderList is orderListBody decoded.
var wantOrderList = []Order{
	*wantOrderDetails,
	{
		ID: "order-2", Kind: "bridge", Profile: orderProfileID,
		Address: "0x1111111111111111111111111111111111111111", Chain: ChainGnosis, Currency: CurrencyEUR,
		Amount: "10",
		Counterpart: Counterpart{Identifier: CounterpartIdentifier{
			Standard: CounterpartStandardChain, Address: "0x2222222222222222222222222222222222222222", Chain: ChainEthereum,
		}},
		State: "queued",
		Meta:  OrderMeta{PlacedAt: time.Date(2024, time.July, 13, 0, 0, 0, 0, time.UTC), TxHashes: []string{}},
	},
}

// getOrder calls GetOrder on client and fails the test on an error.
func getOrder(t *testing.T, client *Client, orderID string) *Order {
	t.Helper()
	got, err := client.GetOrder(t.Context(), orderID)
	if err != nil {
		t.Fatalf("GetOrder error = %v", err)
	}
	return got
}

// listOrders calls ListOrders on client and fails the test on an error.
func listOrders(t *testing.T, client *Client, opts *ListOrdersOptions) []Order {
	t.Helper()
	got, err := client.ListOrders(t.Context(), opts)
	if err != nil {
		t.Fatalf("ListOrders error = %v", err)
	}
	return got
}

func TestListOrdersRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderListBody)
	listOrders(t, client, nil)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/orders",
		authorization: "Bearer " + captureToken,
	})
}

func TestListOrdersFiltered(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderListBody)
	listOrders(t, client, &ListOrdersOptions{
		Address: redeemWallet,
		TxHash:  orderTxHash,
		Profile: orderProfileID,
		Memo:    "Invoice 42",
		State:   OrderStateProcessed,
	})

	got := <-captured
	assertRequest(t, got, wantRequest{
		method: http.MethodGet,
		path:   "/orders",
		query: url.Values{
			"address": {redeemWallet},
			"txHash":  {orderTxHash},
			"profile": {orderProfileID},
			"memo":    {"Invoice 42"},
			"state":   {"processed"},
		},
		authorization: "Bearer " + captureToken,
	})
	want := "address=" + redeemWallet + "&memo=Invoice+42&profile=" + orderProfileID +
		"&state=processed&txHash=" + orderTxHash
	if got.url.RawQuery != want {
		t.Errorf("query = %q, want %q", got.url.RawQuery, want)
	}
}

func TestListOrdersEmptyOptions(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderListBody)
	listOrders(t, client, &ListOrdersOptions{})
	assertQuery(t, (<-captured).url, nil)
}

func TestListOrdersDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, orderListBody)
	if got := listOrders(t, client, nil); !reflect.DeepEqual(got, wantOrderList) {
		t.Errorf("ListOrders = %+v, want %+v", got, wantOrderList)
	}
}

func TestListOrdersMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListOrders(t.Context(), nil)
	if got != nil {
		t.Errorf("ListOrders = %+v, want nil", got)
	}
	prefix := "monerium: GET /orders: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestGetOrderRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderDetailsBody)
	getOrder(t, client, listedOrderID)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/orders/" + listedOrderID,
		authorization: "Bearer " + captureToken,
	})
}

func TestGetOrderDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, orderDetailsBody)
	if got := getOrder(t, client, listedOrderID); !reflect.DeepEqual(got, wantOrderDetails) {
		t.Errorf("GetOrder = %+v, want %+v", got, wantOrderDetails)
	}
}

func TestGetOrderEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderDetailsBody)
	getOrder(t, client, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/orders/..%2Fauth%2Fcontext"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetOrderEmptyID(t *testing.T) {
	for _, orderID := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.GetOrder(t.Context(), orderID)
		assertNilOrder(t, got)
		if err == nil || err.Error() != "monerium: GetOrder needs an order ID" {
			t.Errorf("GetOrder(%q) error = %v, want %q", orderID, err, "monerium: GetOrder needs an order ID")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("GetOrder(%q) sent %d requests, want 0", orderID, calls)
		}
	}
}

func TestGetOrderNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Order not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.GetOrder(t.Context(), listedOrderID)
	assertNilOrder(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}

// assertNilOrder checks that a failed call returned no order.
func assertNilOrder(t *testing.T, got *Order) {
	t.Helper()
	if got != nil {
		t.Errorf("Order = %+v, want nil", got)
	}
}
