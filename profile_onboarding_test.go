package monerium

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// onboardingFileID is the uploaded file ID the verification tests submit.
const onboardingFileID = "3a5f8e2c-9b1d-4c7e-8f6a-2d4b9c1e7a50"

// onboardingMethods calls each onboarding method with a minimal request,
// keyed by the method name; resource is the last path segment it sends.
var onboardingMethods = []struct {
	name     string
	resource string
	call     func(ctx context.Context, c *Client, profileID string) error
}{
	{"ShareProfileKYC", "share", func(ctx context.Context, c *Client, id string) error {
		return c.ShareProfileKYC(ctx, id, ShareProfileKYCRequest{Kind: ProfileKindPersonal, Token: "tok"})
	}},
	{"UpdateProfileDetails", "details", func(ctx context.Context, c *Client, id string) error {
		return c.UpdateProfileDetails(ctx, id, UpdateProfileDetailsRequest{Personal: json.RawMessage(`{}`)})
	}},
	{"UpdateProfileForm", "form", func(ctx context.Context, c *Client, id string) error {
		return c.UpdateProfileForm(ctx, id, UpdateProfileFormRequest{Corporate: &CorporateForm{}})
	}},
	{"UpdateProfileVerifications", "verifications", func(ctx context.Context, c *Client, id string) error {
		return c.UpdateProfileVerifications(ctx, id, UpdateProfileVerificationsRequest{
			Personal: []VerificationUpdate{{Kind: VerificationKindSourceOfFunds}},
		})
	}},
}

// assertOnboardingRequest checks that got is a request with method to the
// profileID resource carrying body as JSON.
func assertOnboardingRequest(t *testing.T, got capturedRequest, method, resource, body string) {
	t.Helper()
	assertRequest(t, got, wantRequest{
		method:        method,
		path:          "/profiles/" + profileID + "/" + resource,
		query:         nil,
		authorization: "Bearer " + captureToken,
		contentType:   "application/json",
		body:          body,
	})
}

func TestShareProfileKYCRequestShape(t *testing.T) {
	tests := []struct {
		kind ProfileKind
		body string
	}{
		{ProfileKindPersonal, `{"provider":"sumsub","personal":{"token":"husheu817472"}}`},
		{ProfileKindCorporate, `{"provider":"sumsub","corporate":{"token":"husheu817472"}}`},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "")
			req := ShareProfileKYCRequest{Kind: tt.kind, Token: "husheu817472"}
			if err := client.ShareProfileKYC(t.Context(), profileID, req); err != nil {
				t.Fatalf("ShareProfileKYC error = %v", err)
			}

			assertOnboardingRequest(t, <-captured, http.MethodPost, "share", tt.body)
		})
	}
}

func TestUpdateProfileDetailsRequestShape(t *testing.T) {
	personal := `{"firstName":"Jane","lastName":"Doe","idDocument":{"number":"X1","kind":"passport"},"futureField":1}`
	corporate := `{"name":"Acme Ltd","registrationNumber":"12345678","country":"GB"}`
	tests := []struct {
		name string
		req  UpdateProfileDetailsRequest
		body string
	}{
		{"personal", UpdateProfileDetailsRequest{Personal: json.RawMessage(personal)}, `{"personal":` + personal + `}`},
		{"corporate", UpdateProfileDetailsRequest{Corporate: json.RawMessage(corporate)}, `{"corporate":` + corporate + `}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "{}")
			if err := client.UpdateProfileDetails(t.Context(), profileID, tt.req); err != nil {
				t.Fatalf("UpdateProfileDetails error = %v", err)
			}

			assertOnboardingRequest(t, <-captured, http.MethodPatch, "details", tt.body)
		})
	}
}

func TestUpdateProfileDetailsInvalidJSON(t *testing.T) {
	srv, requests := startCountingServer(t)
	client := newServerClient(t, srv.URL, WithTokenSource(staticSource(captureToken)))

	err := client.UpdateProfileDetails(t.Context(), profileID,
		UpdateProfileDetailsRequest{Personal: json.RawMessage("{\"firstName\":")})
	if err == nil || !strings.HasPrefix(err.Error(), "monerium: ") {
		t.Errorf("UpdateProfileDetails error = %v, want one starting with %q", err, "monerium: ")
	}
	if calls := requests.Load(); calls != 0 {
		t.Errorf("server received %d requests, want 0", calls)
	}
}

func TestUpdateProfileVerificationsRequestShape(t *testing.T) {
	tests := []struct {
		name string
		req  UpdateProfileVerificationsRequest
		body string
	}{
		{
			"personal",
			UpdateProfileVerificationsRequest{Personal: []VerificationUpdate{{
				Kind:      VerificationKindSourceOfFunds,
				Documents: []VerificationDocument{{Kind: DocumentKindSourceOfFunds, FileID: onboardingFileID}},
			}}},
			`{"personal":[{"kind":"sourceOfFunds","documents":[{"kind":"sourceOfFunds","fileId":"` + onboardingFileID + `"}]}]}`,
		},
		{
			"corporate",
			UpdateProfileVerificationsRequest{Corporate: []VerificationUpdate{
				{
					Kind:     VerificationKindIDDocument,
					PersonID: "person-1",
					Documents: []VerificationDocument{
						{Kind: DocumentKindPassport, FileID: onboardingFileID, Side: DocumentSideFront},
					},
				},
				{Kind: VerificationKindCorporateName},
			}},
			`{"corporate":[` +
				`{"kind":"idDocument","personId":"person-1","documents":[{"kind":"passport","fileId":"` + onboardingFileID + `","side":"front"}]},` +
				`{"kind":"corporateName"}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "{}")
			if err := client.UpdateProfileVerifications(t.Context(), profileID, tt.req); err != nil {
				t.Fatalf("UpdateProfileVerifications error = %v", err)
			}

			assertOnboardingRequest(t, <-captured, http.MethodPatch, "verifications", tt.body)
		})
	}
}

func TestOnboardingEmptyProfileID(t *testing.T) {
	for _, method := range onboardingMethods {
		for _, id := range []string{"", "  \t", ".", ".."} {
			srv, requests := startCountingServer(t)
			client := newServerClient(t, srv.URL)

			err := method.call(t.Context(), client, id)
			want := "monerium: " + method.name + " needs a profile ID"
			if err == nil || !strings.HasPrefix(err.Error(), want) {
				t.Errorf("%s(%q) error = %v, want one starting with %q", method.name, id, err, want)
			}
			if calls := requests.Load(); calls != 0 {
				t.Errorf("%s(%q) sent %d requests, want 0", method.name, id, calls)
			}
		}
	}
}

func TestShareProfileKYCRejectsKind(t *testing.T) {
	const token = "sumsub-tok-secret"
	for _, kind := range []ProfileKind{"", "  ", "provider"} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		err := client.ShareProfileKYC(t.Context(), profileID, ShareProfileKYCRequest{Kind: kind, Token: token})
		if err == nil || !strings.HasPrefix(err.Error(), "monerium: ShareProfileKYC") || strings.Contains(err.Error(), token) {
			t.Errorf("ShareProfileKYC(kind %q) error = %v, want one starting with %q without the token",
				kind, err, "monerium: ShareProfileKYC")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("ShareProfileKYC(kind %q) sent %d requests, want 0", kind, calls)
		}
	}
}

func TestOnboardingEscapesID(t *testing.T) {
	for _, method := range onboardingMethods {
		t.Run(method.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusAccepted, "")
			if err := method.call(t.Context(), client, "../auth/context"); err != nil {
				t.Fatalf("%s error = %v", method.name, err)
			}

			want := "/profiles/..%2Fauth%2Fcontext/" + method.resource
			if got := (<-captured).url.EscapedPath(); got != want {
				t.Errorf("escaped path = %q, want %q", got, want)
			}
		})
	}
}
