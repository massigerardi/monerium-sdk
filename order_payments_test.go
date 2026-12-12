package monerium

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// orderPaymentsBody is a GET /orders/{orderId}/payments response for
// listedOrderID with two payments: a processed SEPA payout with every field
// set, and a payment with an unknown direction and type, no meta and an
// unknown item field. It also has an unknown top-level field.
const orderPaymentsBody = `{"payments": [
	{"id": "e69940ba-9286-11f1-accf-bac9bf26c37d", "orderId": "` + listedOrderID + `",
	 "direction": "out", "currency": "eur", "amount": "1.23",
	 "counterpart": {"identifier": {"standard": "iban", "iban": "` + redeemIBAN + `"},
	 "details": {"firstName": "Jane", "lastName": "Doe", "country": "IS"}},
	 "memo": "Invoice 42", "referenceNumber": "RF18539007547034",
	 "reference": "3DA2AF392E26EE11911E00155DBDB493", "type": "SEPA",
	 "uetr": "eb6305c9-1f7f-49de-aed0-16487c27b42d", "instructionId": "INSTR-0001",
	 "meta": {"processedAt": "2024-07-12T12:05:00.456Z"}},
	{"id": "payment-2", "orderId": "` + listedOrderID + `", "direction": "sideways", "currency": "eur",
	 "amount": "1.23", "counterpart": {"identifier": {"standard": "iban", "iban": "` + redeemIBAN + `"}},
	 "type": "CARRIER_PIGEON", "returnReason": "AC04"}
], "total": 2, "cursor": "next"}`

// wantOrderPayments is orderPaymentsBody decoded.
var wantOrderPayments = &OrderPayments{
	Payments: []Payment{
		{
			ID: "e69940ba-9286-11f1-accf-bac9bf26c37d", OrderID: listedOrderID,
			Direction: PaymentDirectionOut, Currency: CurrencyEUR, Amount: "1.23",
			Counterpart: Counterpart{
				Identifier: CounterpartIdentifier{Standard: CounterpartStandardIBAN, IBAN: redeemIBAN},
				Details:    CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
			},
			Memo:            "Invoice 42",
			ReferenceNumber: "RF18539007547034",
			Reference:       "3DA2AF392E26EE11911E00155DBDB493",
			Type:            PaymentTypeSEPA,
			UETR:            "eb6305c9-1f7f-49de-aed0-16487c27b42d",
			InstructionID:   "INSTR-0001",
			Meta:            PaymentMeta{ProcessedAt: time.Date(2024, time.July, 12, 12, 5, 0, 456_000_000, time.UTC)},
		},
		{
			ID: "payment-2", OrderID: listedOrderID, Direction: "sideways", Currency: CurrencyEUR, Amount: "1.23",
			Counterpart: Counterpart{
				Identifier: CounterpartIdentifier{Standard: CounterpartStandardIBAN, IBAN: redeemIBAN},
			},
			Type: "CARRIER_PIGEON",
		},
	},
	Total: 2,
}

// listOrderPayments calls ListOrderPayments on client and fails the test on
// an error.
func listOrderPayments(t *testing.T, client *Client, orderID string) *OrderPayments {
	t.Helper()
	got, err := client.ListOrderPayments(t.Context(), orderID)
	if err != nil {
		t.Fatalf("ListOrderPayments error = %v", err)
	}
	return got
}

func TestListOrderPaymentsRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderPaymentsBody)
	listOrderPayments(t, client, listedOrderID)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/orders/" + listedOrderID + "/payments",
		authorization: "Bearer " + captureToken,
	})
}

func TestListOrderPaymentsDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, orderPaymentsBody)
	if got := listOrderPayments(t, client, listedOrderID); !reflect.DeepEqual(got, wantOrderPayments) {
		t.Errorf("ListOrderPayments = %+v, want %+v", got, wantOrderPayments)
	}
}

func TestListOrderPaymentsEmptyResult(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, `{"payments":[],"total":0}`)
	got := listOrderPayments(t, client, listedOrderID)
	if got == nil || got.Total != 0 || len(got.Payments) != 0 {
		t.Errorf("ListOrderPayments = %+v, want Total 0 and no payments", got)
	}
}

func TestListOrderPaymentsMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListOrderPayments(t.Context(), listedOrderID)
	assertNilOrderPayments(t, got)
	prefix := "monerium: GET /orders/" + listedOrderID + "/payments: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestListOrderPaymentsEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, orderPaymentsBody)
	listOrderPayments(t, client, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/orders/..%2Fauth%2Fcontext/payments"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestListOrderPaymentsEmptyID(t *testing.T) {
	const want = "monerium: ListOrderPayments needs an order ID"
	for _, orderID := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.ListOrderPayments(t.Context(), orderID)
		assertNilOrderPayments(t, got)
		if err == nil || err.Error() != want {
			t.Errorf("ListOrderPayments(%q) error = %v, want %q", orderID, err, want)
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("ListOrderPayments(%q) sent %d requests, want 0", orderID, calls)
		}
	}
}

func TestListOrderPaymentsNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Order not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.ListOrderPayments(t.Context(), listedOrderID)
	assertNilOrderPayments(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}

// assertNilOrderPayments checks that a failed call returned no result.
func assertNilOrderPayments(t *testing.T, got *OrderPayments) {
	t.Helper()
	if got != nil {
		t.Errorf("OrderPayments = %+v, want nil", got)
	}
}
