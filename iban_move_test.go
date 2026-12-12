package monerium

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// moveIBANWallet is the address the MoveIBAN tests move detailsIBAN to.
const moveIBANWallet = "0x2D1bE3f9a8C7b6E5d4F3a2B1c0D9e8F7a6B5c4D3"

// moveIBANRequest is the request the MoveIBAN tests send.
var moveIBANRequest = MoveIBANRequest{Address: moveIBANWallet, Chain: ChainSepolia}

func TestMoveIBANRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, `{}`)
	if err := client.MoveIBAN(t.Context(), detailsIBAN, moveIBANRequest); err != nil {
		t.Fatalf("MoveIBAN error = %v", err)
	}

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodPatch,
		path:          "/ibans/" + string(detailsIBAN),
		query:         nil,
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          `{"address":"` + moveIBANWallet + `","chain":"sepolia"}`,
	})
}

func TestMoveIBANNormalizesIBAN(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, `{}`)
	if err := client.MoveIBAN(t.Context(), "ee12 7310 1381 5551 2606 6826 02", moveIBANRequest); err != nil {
		t.Fatalf("MoveIBAN error = %v", err)
	}

	if got, want := (<-captured).url.EscapedPath(), "/ibans/EE127310138155512606682602"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestMoveIBANEscapesIBAN(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, `{}`)
	if err := client.MoveIBAN(t.Context(), "../auth/context", moveIBANRequest); err != nil {
		t.Fatalf("MoveIBAN error = %v", err)
	}

	if got, want := (<-captured).url.EscapedPath(), "/ibans/..%2FAUTH%2FCONTEXT"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestMoveIBANEmptyIBAN(t *testing.T) {
	for _, iban := range []IBAN{"", "  \t"} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		err := client.MoveIBAN(t.Context(), iban, moveIBANRequest)
		if err == nil || !strings.HasPrefix(err.Error(), "monerium: MoveIBAN") {
			t.Errorf("MoveIBAN(%q) error = %v, want one starting with %q", iban, err, "monerium: MoveIBAN")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("MoveIBAN(%q) sent %d requests, want 0", iban, calls)
		}
	}
}

func TestMoveIBANSuccess(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"200 empty object", http.StatusOK, `{}`},
		{"200 empty body", http.StatusOK, ""},
		{"202 empty body", http.StatusAccepted, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := startCaptureClient(t, tt.status, tt.body)
			if err := client.MoveIBAN(t.Context(), detailsIBAN, moveIBANRequest); err != nil {
				t.Errorf("MoveIBAN error = %v, want nil", err)
			}
		})
	}
}

func TestMoveIBANBadRequest(t *testing.T) {
	srv, requests := startStatusServer(t, http.StatusBadRequest)
	client := newServerClient(t, srv.URL)

	err := client.MoveIBAN(t.Context(), detailsIBAN, moveIBANRequest)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	wantPath := "/ibans/" + string(detailsIBAN)
	if apiErr.Method != http.MethodPatch || apiErr.Path != wantPath {
		t.Errorf("APIError = %s %s, want PATCH %s", apiErr.Method, apiErr.Path, wantPath)
	}
	assertCount(t, "requests", requests, 1)
}

func TestMoveIBANNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"IBAN not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	err := client.MoveIBAN(t.Context(), detailsIBAN, moveIBANRequest)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}
