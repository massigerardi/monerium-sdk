package monerium

import (
	"errors"
	"net/http"
	"testing"
)

const (
	// linkAddressWallet is the wallet address the LinkAddress tests link.
	linkAddressWallet = "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5"
	// linkAddressSignature is the signature the LinkAddress tests send.
	linkAddressSignature = "0xabc123"
)

func TestLinkAddressMessage(t *testing.T) {
	if want := "I hereby declare that I am the address owner."; LinkAddressMessage != want {
		t.Errorf("LinkAddressMessage = %q, want %q", LinkAddressMessage, want)
	}
}

func TestLinkAddressRequestShape(t *testing.T) {
	tests := []struct {
		name    string
		profile string
		body    string
	}{
		{
			"with profile",
			profileID,
			`{"profile":"` + profileID + `","address":"` + linkAddressWallet + `","chain":"sepolia",` +
				`"message":"` + LinkAddressMessage + `","signature":"` + linkAddressSignature + `"}`,
		},
		{
			"without profile",
			"",
			`{"address":"` + linkAddressWallet + `","chain":"sepolia",` +
				`"message":"` + LinkAddressMessage + `","signature":"` + linkAddressSignature + `"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusCreated, "{}")
			req := LinkAddressRequest{
				Profile:   tt.profile,
				Address:   linkAddressWallet,
				Chain:     ChainSepolia,
				Signature: linkAddressSignature,
			}
			if _, err := client.LinkAddress(t.Context(), req); err != nil {
				t.Fatalf("LinkAddress error = %v", err)
			}

			assertRequest(t, <-captured, wantRequest{
				method:        http.MethodPost,
				path:          "/addresses",
				query:         nil,
				authorization: "Bearer " + captureToken,
				contentType:   "application/json",
				body:          tt.body,
			})
		})
	}
}

func TestLinkAddressStatus(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantPending bool
	}{
		{"201 linked", http.StatusCreated, "{}", false},
		{"202 pending", http.StatusAccepted, `{"code":202,"status":"Accepted"}`, true},
		{"202 empty body", http.StatusAccepted, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := startCaptureClient(t, tt.status, tt.body)
			got, err := client.LinkAddress(t.Context(), LinkAddressRequest{
				Address:   linkAddressWallet,
				Chain:     ChainSepolia,
				Signature: "0x",
			})
			if err != nil {
				t.Fatalf("LinkAddress error = %v", err)
			}
			if got.Pending != tt.wantPending {
				t.Errorf("Pending = %t, want %t", got.Pending, tt.wantPending)
			}
		})
	}
}

func TestLinkAddressBadRequest(t *testing.T) {
	srv, requests := startStatusServer(t, http.StatusBadRequest)
	client := newServerClient(t, srv.URL)

	got, err := client.LinkAddress(t.Context(), LinkAddressRequest{
		Address:   linkAddressWallet,
		Chain:     ChainSepolia,
		Signature: linkAddressSignature,
	})
	if got != (LinkAddressResult{}) {
		t.Errorf("result = %+v, want zero", got)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	if apiErr.Method != http.MethodPost || apiErr.Path != "/addresses" {
		t.Errorf("APIError = %s %s, want POST /addresses", apiErr.Method, apiErr.Path)
	}
	assertCount(t, "requests", requests, 1)
}
