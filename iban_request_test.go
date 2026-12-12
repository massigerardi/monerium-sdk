package monerium

import (
	"errors"
	"net/http"
	"testing"
)

// requestIBANWallet is the wallet address the RequestIBAN tests send.
const requestIBANWallet = "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5"

// requestIBANRequest is the request the RequestIBAN tests send.
var requestIBANRequest = IBANRequest{Address: requestIBANWallet, Chain: ChainSepolia}

func TestRequestIBANRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusAccepted, "")
	if _, err := client.RequestIBAN(t.Context(), requestIBANRequest); err != nil {
		t.Fatalf("RequestIBAN error = %v", err)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPost,
		path:          "/ibans",
		query:         nil,
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"address":"` + requestIBANWallet + `","chain":"sepolia"}`,
	})
}

func TestRequestIBANStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   IBANRequestOutcome
	}{
		{"201 created", http.StatusCreated, "{}", IBANRequestCreated},
		{"200 created", http.StatusOK, "{}", IBANRequestCreated},
		{"202 empty body", http.StatusAccepted, "", IBANRequestPending},
		{"202 pending", http.StatusAccepted, `{"code":202,"status":"Accepted"}`, IBANRequestPending},
		{"304 not modified", http.StatusNotModified, "", IBANRequestNotModified},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := startCaptureClient(t, tt.status, tt.body)
			got, err := client.RequestIBAN(t.Context(), requestIBANRequest)
			if err != nil {
				t.Fatalf("RequestIBAN error = %v", err)
			}
			if got.Outcome != tt.want {
				t.Errorf("Outcome = %q, want %q", got.Outcome, tt.want)
			}
		})
	}
}

func TestRequestIBANBadRequest(t *testing.T) {
	srv, requests := startStatusServer(t, http.StatusBadRequest)
	client := newServerClient(t, srv.URL)

	got, err := client.RequestIBAN(t.Context(), requestIBANRequest)
	if got != (IBANRequestResult{}) {
		t.Errorf("result = %+v, want zero", got)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	if apiErr.Method != http.MethodPost || apiErr.Path != "/ibans" {
		t.Errorf("APIError = %s %s, want POST /ibans", apiErr.Method, apiErr.Path)
	}
	assertCount(t, "requests", requests, 1)
}

func TestRequestIBANNotModifiedSentOnce(t *testing.T) {
	srv, requests := startStatusServer(t, http.StatusNotModified)
	client := newServerClient(t, srv.URL)

	got, err := client.RequestIBAN(t.Context(), requestIBANRequest)
	if err != nil {
		t.Fatalf("RequestIBAN error = %v", err)
	}
	if got.Outcome != IBANRequestNotModified {
		t.Errorf("Outcome = %q, want %q", got.Outcome, IBANRequestNotModified)
	}
	assertCount(t, "requests", requests, 1)
}
