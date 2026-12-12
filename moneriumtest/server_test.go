package moneriumtest_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/monerium-sdk"
	"github.com/massigerardi/monerium-sdk/moneriumtest"
)

// startServer starts a fake server that is closed when the test ends.
func startServer(t *testing.T) *moneriumtest.Server {
	t.Helper()
	srv := moneriumtest.NewServer()
	t.Cleanup(srv.Close)
	return srv
}

// newPartnerClient returns a client for srv that authenticates with partner
// credentials at srv's /auth/token.
func newPartnerClient(t *testing.T, srv *moneriumtest.Server) *monerium.Client {
	t.Helper()
	client, err := monerium.NewClient(srv.Environment(),
		monerium.WithCredentials(monerium.Credentials{ClientID: "id", ClientSecret: "secret"}))
	if err != nil {
		t.Fatalf("NewClient error = %v", err)
	}
	return client
}

// sampleOrder returns a processed order with every top-level field set.
func sampleOrder(id string) monerium.Order {
	return monerium.Order{
		ID:       id,
		Kind:     monerium.OrderKindRedeem,
		Profile:  "p1",
		Address:  "0x59cFC0Bd2a2E3d4A2C3cA4E3A4C2A3D2E3F4A5B6",
		Chain:    monerium.ChainGnosis,
		Currency: monerium.CurrencyEUR,
		Amount:   "10.50",
		Counterpart: monerium.Counterpart{
			Identifier: monerium.CounterpartIdentifier{Standard: monerium.CounterpartStandardIBAN, IBAN: "GR1601101250000000012300695"},
			Details:    monerium.CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "GR"},
		},
		Memo:  "invoice 7",
		State: monerium.OrderStateProcessed,
		Meta: monerium.OrderMeta{
			PlacedAt:    time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			ProcessedAt: time.Date(2026, 12, 1, 10, 5, 0, 0, time.UTC),
			TxHashes:    []string{"0xabc"},
		},
	}
}

// requireAPIError returns err as an *monerium.APIError, failing the test
// when it is not one.
func requireAPIError(t *testing.T, err error) *monerium.APIError {
	t.Helper()
	apiErr, ok := errors.AsType[*monerium.APIError](err)
	if !ok {
		t.Fatalf("error = %v, want *monerium.APIError", err)
	}
	return apiErr
}

func TestPartnerCredentialsGetOrder(t *testing.T) {
	srv := startServer(t)
	want := sampleOrder("o1")
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, want)
	got, err := newPartnerClient(t, srv).GetOrder(context.Background(), "o1")
	if err != nil {
		t.Fatalf("GetOrder error = %v", err)
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("GetOrder = %+v, want %+v", *got, want)
	}
}

func TestUnregisteredRouteNotFound(t *testing.T) {
	srv := startServer(t)
	_, err := newPartnerClient(t, srv).GetOrder(context.Background(), "missing")
	if !errors.Is(err, monerium.ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false for %v", err)
	}
	apiErr := requireAPIError(t, err)
	if apiErr.Code != http.StatusNotFound || apiErr.Status != "Not Found" {
		t.Errorf("Code, Status = %d, %q, want 404, %q", apiErr.Code, apiErr.Status, "Not Found")
	}
	if !strings.Contains(apiErr.Message, "GET") || !strings.Contains(apiErr.Message, "/orders/missing") {
		t.Errorf("Message = %q, want it to name GET /orders/missing", apiErr.Message)
	}
}

func TestErrorBody(t *testing.T) {
	srv := startServer(t)
	body := moneriumtest.Error{Code: 422, Status: "Unprocessable Entity", Message: "invalid", Errors: map[string]string{"amount": "too small"}}
	srv.Respond(http.MethodPost, "/orders", http.StatusUnprocessableEntity, body)
	_, err := newPartnerClient(t, srv).PlaceOrder(context.Background(), monerium.PlaceOrderRequest{ID: "o1"})
	if !errors.Is(err, monerium.ErrValidation) {
		t.Errorf("errors.Is(err, ErrValidation) = false for %v", err)
	}
	apiErr := requireAPIError(t, err)
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("StatusCode = %d, want 422", apiErr.StatusCode)
	}
	got := moneriumtest.Error{Code: apiErr.Code, Status: apiErr.Status, Message: apiErr.Message, Errors: apiErr.Errors}
	if !reflect.DeepEqual(got, body) {
		t.Errorf("APIError body = %+v, want %+v", got, body)
	}
}

func TestTokenEndpointOverride(t *testing.T) {
	srv := startServer(t)
	srv.Respond(http.MethodPost, "/auth/token", http.StatusUnauthorized,
		moneriumtest.Error{Code: 401, Status: "Unauthorized", Message: "bad client"})
	_, err := newPartnerClient(t, srv).GetOrder(context.Background(), "o1")
	apiErr := requireAPIError(t, err)
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Path != "/auth/token" {
		t.Errorf("StatusCode, Path = %d, %q, want 401, /auth/token", apiErr.StatusCode, apiErr.Path)
	}
}

func TestRespondReplacesEarlierResponse(t *testing.T) {
	srv := startServer(t)
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("first"))
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("o1"))
	got, err := newPartnerClient(t, srv).GetOrder(context.Background(), "o1")
	if err != nil {
		t.Fatalf("GetOrder error = %v", err)
	}
	if got.ID != "o1" {
		t.Errorf("ID = %q, want the replacement's %q", got.ID, "o1")
	}
}

func TestRespondPanicsOnUnencodableBody(t *testing.T) {
	srv := startServer(t)
	defer func() {
		message, ok := recover().(string)
		if !ok || !strings.HasPrefix(message, "moneriumtest: ") {
			t.Errorf("panic = %q, want a message starting %q", message, "moneriumtest: ")
		}
	}()
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, make(chan int))
}

func TestRespondConcurrentWithRequests(t *testing.T) {
	srv := startServer(t)
	srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("o1"))
	client := newPartnerClient(t, srv)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 50 {
			srv.Respond(http.MethodGet, "/orders/o1", http.StatusOK, sampleOrder("o1"))
		}
	}()
	for range 50 {
		if _, err := client.GetOrder(context.Background(), "o1"); err != nil {
			t.Errorf("GetOrder error = %v", err)
		}
	}
	<-done
}
