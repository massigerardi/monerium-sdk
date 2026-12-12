package monerium

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// closeProfilePath is the path CloseProfile sends for profileID.
const closeProfilePath = "/profiles/" + profileID + "/state"

func TestCloseProfileRequestShape(t *testing.T) {
	tests := []struct {
		name string
		req  CloseProfileRequest
		body string
	}{
		{
			"reason code only",
			CloseProfileRequest{ReasonCode: ProfileReasonCodeUserRequested},
			`{"state":"closed","reasonCode":"user-requested"}`,
		},
		{
			"reason code and reason",
			CloseProfileRequest{ReasonCode: ProfileReasonCodeOther, Reason: "Customer moved abroad"},
			`{"state":"closed","reasonCode":"other","reason":"Customer moved abroad"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "")
			if err := client.CloseProfile(t.Context(), profileID, tt.req); err != nil {
				t.Fatalf("CloseProfile error = %v", err)
			}

			assertRequest(t, <-captured, wantRequest{
				method:        http.MethodPatch,
				path:          closeProfilePath,
				query:         nil,
				authorization: "Bearer " + captureToken,
				contentType:   "application/json",
				body:          tt.body,
			})
		})
	}
}

func TestCloseProfileEmptyID(t *testing.T) {
	for _, id := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		err := client.CloseProfile(t.Context(), id, CloseProfileRequest{ReasonCode: ProfileReasonCodeUserRequested})
		if err == nil || err.Error() != "monerium: CloseProfile needs a profile ID" {
			t.Errorf("CloseProfile(%q) error = %v, want %q", id, err, "monerium: CloseProfile needs a profile ID")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("CloseProfile(%q) sent %d requests, want 0", id, calls)
		}
	}
}

func TestCloseProfileEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusAccepted, "")
	if err := client.CloseProfile(t.Context(), "../auth/context", CloseProfileRequest{ReasonCode: ProfileReasonCodeDuplicate}); err != nil {
		t.Fatalf("CloseProfile error = %v", err)
	}

	if got, want := (<-captured).url.EscapedPath(), "/profiles/..%2Fauth%2Fcontext/state"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestCloseProfileConflict(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":409,"status":"Conflict","message":"Profile is already closed"}`))
	}))
	t.Cleanup(srv.Close)
	client := newServerClient(t, srv.URL, WithTokenSource(staticSource(captureToken)))

	err := client.CloseProfile(t.Context(), profileID, CloseProfileRequest{ReasonCode: ProfileReasonCodeUserRequested})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusConflict || apiErr.Message != "Profile is already closed" {
		t.Errorf("APIError = %d %q, want %d %q", apiErr.StatusCode, apiErr.Message, http.StatusConflict, "Profile is already closed")
	}
	if apiErr.Method != http.MethodPatch || apiErr.Path != closeProfilePath {
		t.Errorf("APIError = %s %s, want PATCH %s", apiErr.Method, apiErr.Path, closeProfilePath)
	}
	if calls := requests.Load(); calls != 1 {
		t.Errorf("server received %d requests, want 1", calls)
	}
}
