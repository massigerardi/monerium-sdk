package monerium

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// requestIBANWallet is the wallet address the RequestIBAN tests send.
const requestIBANWallet = "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5"

// requestIBANRequest is the request the RequestIBAN tests send.
var requestIBANRequest = IBANRequest{Address: requestIBANWallet, Chain: ChainSepolia}

// ibanAlreadyRequestedBody is the 400 body the sandbox sends for a profile
// that already has an IBAN.
const ibanAlreadyRequestedBody = `{"code":400,"status":"Bad Request","message":"IBAN already requested or provisioned for this profile"}`

// startBadRequestServer starts a server that answers every request with 400
// and body, and counts the requests it receives.
func startBadRequestServer(t *testing.T, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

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
		{"400 already requested", http.StatusBadRequest, ibanAlreadyRequestedBody, IBANRequestNotModified},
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

func TestRequestIBANAlreadyRequestedSentOnce(t *testing.T) {
	srv, requests := startBadRequestServer(t, ibanAlreadyRequestedBody)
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

func TestRequestIBANOtherBadRequestMessage(t *testing.T) {
	srv, requests := startBadRequestServer(t, `{"code":400,"status":"Bad Request","message":"Address not linked"}`)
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
	if apiErr.Message != "Address not linked" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "Address not linked")
	}
	assertCount(t, "requests", requests, 1)
}
