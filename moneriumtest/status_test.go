package moneriumtest_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/massigerardi/monerium-sdk"
)

func TestRequestIBANOutcomes(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   monerium.IBANRequestOutcome
	}{
		{name: "accepted", status: http.StatusAccepted, want: monerium.IBANRequestPending},
		{name: "not modified", status: http.StatusNotModified, want: monerium.IBANRequestNotModified},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := startServer(t)
			srv.Respond(http.MethodPost, "/ibans", tt.status, nil)
			got, err := newPartnerClient(t, srv).RequestIBAN(context.Background(), monerium.IBANRequest{Address: "0xabc", Chain: monerium.ChainGnosis})
			if err != nil {
				t.Fatalf("RequestIBAN error = %v", err)
			}
			if got.Outcome != tt.want {
				t.Errorf("Outcome = %q, want %q", got.Outcome, tt.want)
			}
		})
	}
}

func TestLinkAddressOutcomes(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		wantPending bool
	}{
		{name: "created", status: http.StatusCreated, wantPending: false},
		{name: "accepted", status: http.StatusAccepted, wantPending: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := startServer(t)
			srv.Respond(http.MethodPost, "/addresses", tt.status, nil)
			got, err := newPartnerClient(t, srv).LinkAddress(context.Background(),
				monerium.LinkAddressRequest{Address: "0xabc", Chain: monerium.ChainGnosis, Signature: "0x"})
			if err != nil {
				t.Fatalf("LinkAddress error = %v", err)
			}
			if got.Pending != tt.wantPending {
				t.Errorf("Pending = %v, want %v", got.Pending, tt.wantPending)
			}
		})
	}
}

func TestPlaceOrderWithRegisteredID(t *testing.T) {
	srv := startServer(t)
	want := sampleOrder("6a8a3c6e-2f1d-4b7e-9c3a-1d2e3f4a5b6c")
	srv.Respond(http.MethodPost, "/orders", http.StatusOK, want)
	got, err := newPartnerClient(t, srv).PlaceOrder(context.Background(), monerium.PlaceOrderRequest{ID: want.ID})
	if err != nil {
		t.Fatalf("PlaceOrder error = %v", err)
	}
	if got.DecodeError != nil {
		t.Fatalf("DecodeError = %v, want nil", got.DecodeError)
	}
	if got.Order == nil || !reflect.DeepEqual(*got.Order, want) {
		t.Errorf("Order = %+v, want %+v", got.Order, want)
	}
}
