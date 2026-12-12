package monerium

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// profileID is the ID the GetProfile tests ask for.
const profileID = "4f079ef8-6d26-11eb-9bc8-acde48001122"

// personalProfileBody is a GET /profiles/{profile} response shaped like the
// OpenAPI ProfilePersonal example.
const personalProfileBody = `{
	"id": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"kind": "personal",
	"name": "Jane Doe",
	"state": "approved",
	"details": {"state": "approved"},
	"form": {"state": "approved"},
	"verifications": [
		{"kind": "idDocument", "state": "approved"},
		{"kind": "facialSimilarity", "state": "approved"},
		{"kind": "proofOfResidency", "state": "review"},
		{"kind": "sourceOfFunds", "state": "pending"}
	],
	"meta": {"reason": "Profile approved after review", "reasonCode": "other"}
}`

// wantPersonalProfile is personalProfileBody decoded.
var wantPersonalProfile = &Profile{
	ID:      "4f079ef8-6d26-11eb-9bc8-acde48001122",
	Kind:    ProfileKindPersonal,
	Name:    "Jane Doe",
	State:   ProfileStateApproved,
	Details: ProfileSection{State: SectionStateApproved},
	Form:    ProfileSection{State: SectionStateApproved},
	Verifications: []ProfileVerification{
		{Kind: VerificationKindIDDocument, State: VerificationStateApproved},
		{Kind: VerificationKindFacialSimilarity, State: VerificationStateApproved},
		{Kind: VerificationKindProofOfResidency, State: VerificationStateReview},
		{Kind: VerificationKindSourceOfFunds, State: VerificationStatePending},
	},
	Meta: ProfileMeta{Reason: "Profile approved after review", ReasonCode: ProfileReasonCodeOther},
}

// corporateProfileBody is a GET /profiles/{profile} response shaped like
// the OpenAPI ProfileCorporate example.
const corporateProfileBody = `{
	"id": "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002",
	"kind": "corporate",
	"name": "Acme Ltd",
	"state": "closed",
	"details": {"state": "approved"},
	"form": {"state": "rejected"},
	"verifications": [
		{"kind": "sourceOfFunds", "state": "approved"},
		{"kind": "corporateName", "state": "approved"},
		{"kind": "corporateAddress", "state": "approved"},
		{"kind": "registrationNumber", "state": "approved"},
		{"kind": "dateOfRegistration", "state": "incomplete"},
		{"kind": "beneficialOwnership", "state": "pending"},
		{"kind": "powerOfAttorney", "state": "rejected"}
	],
	"meta": {"reason": "Closed at the customer's request", "reasonCode": "user-requested"}
}`

// wantCorporateProfile is corporateProfileBody decoded.
var wantCorporateProfile = &Profile{
	ID:      "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002",
	Kind:    ProfileKindCorporate,
	Name:    "Acme Ltd",
	State:   ProfileStateClosed,
	Details: ProfileSection{State: SectionStateApproved},
	Form:    ProfileSection{State: SectionStateRejected},
	Verifications: []ProfileVerification{
		{Kind: VerificationKindSourceOfFunds, State: VerificationStateApproved},
		{Kind: VerificationKindCorporateName, State: VerificationStateApproved},
		{Kind: VerificationKindCorporateAddress, State: VerificationStateApproved},
		{Kind: VerificationKindRegistrationNumber, State: VerificationStateApproved},
		{Kind: VerificationKindDateOfRegistration, State: VerificationStateIncomplete},
		{Kind: VerificationKindBeneficialOwnership, State: VerificationStatePending},
		{Kind: VerificationKindPowerOfAttorney, State: VerificationStateRejected},
	},
	Meta: ProfileMeta{Reason: "Closed at the customer's request", ReasonCode: ProfileReasonCodeUserRequested},
}

// profileListBody is a GET /profiles response with one personal and one
// corporate profile.
const profileListBody = `{"profiles": [
	{"id": "4f079ef8-6d26-11eb-9bc8-acde48001122", "kind": "personal", "name": "Jane Doe", "state": "approved", "meta": {}},
	{"id": "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002", "kind": "corporate", "name": "Acme Ltd", "state": "closed",
	 "meta": {"reason": "Duplicate of another profile", "reasonCode": "duplicate"}}
]}`

// wantProfileList is profileListBody decoded.
var wantProfileList = []ProfileSummary{
	{ID: "4f079ef8-6d26-11eb-9bc8-acde48001122", Kind: ProfileKindPersonal, Name: "Jane Doe", State: ProfileStateApproved},
	{
		ID: "9d5a8c2e-1b3f-11ef-8a4c-0242ac120002", Kind: ProfileKindCorporate, Name: "Acme Ltd", State: ProfileStateClosed,
		Meta: ProfileMeta{Reason: "Duplicate of another profile", ReasonCode: ProfileReasonCodeDuplicate},
	},
}

// getProfile calls GetProfile on client and fails the test on an error.
func getProfile(t *testing.T, client *Client, id string) *Profile {
	t.Helper()
	got, err := client.GetProfile(t.Context(), id)
	if err != nil {
		t.Fatalf("GetProfile error = %v", err)
	}
	return got
}

// listProfiles calls ListProfiles on client and fails the test on an error.
func listProfiles(t *testing.T, client *Client, opts *ListProfilesOptions) []ProfileSummary {
	t.Helper()
	got, err := client.ListProfiles(t.Context(), opts)
	if err != nil {
		t.Fatalf("ListProfiles error = %v", err)
	}
	return got
}

func TestListProfilesRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, profileListBody)
	listProfiles(t, client, nil)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/profiles",
		authorization: "Bearer " + captureToken,
	})
}

func TestListProfilesFiltered(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, profileListBody)
	listProfiles(t, client, &ListProfilesOptions{State: ProfileStateApproved, Kind: ProfileKindCorporate})

	got := <-captured
	assertRequest(t, got, wantRequest{
		method:        http.MethodGet,
		path:          "/profiles",
		query:         url.Values{"state": {"approved"}, "kind": {"corporate"}},
		authorization: "Bearer " + captureToken,
	})
	if want := "kind=corporate&state=approved"; got.url.RawQuery != want {
		t.Errorf("query = %q, want %q", got.url.RawQuery, want)
	}
}

func TestListProfilesEmptyOptions(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, profileListBody)
	listProfiles(t, client, &ListProfilesOptions{})
	assertQuery(t, (<-captured).url, nil)
}

func TestListProfilesDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, profileListBody)
	if got := listProfiles(t, client, nil); !reflect.DeepEqual(got, wantProfileList) {
		t.Errorf("ListProfiles = %+v, want %+v", got, wantProfileList)
	}
}

func TestListProfilesMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListProfiles(t.Context(), nil)
	if got != nil {
		t.Errorf("ListProfiles = %+v, want nil", got)
	}
	prefix := "monerium: GET /profiles: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestGetProfileRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, personalProfileBody)
	getProfile(t, client, profileID)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/profiles/" + profileID,
		authorization: "Bearer " + captureToken,
	})
}

func TestGetProfileDecodesFixtures(t *testing.T) {
	tests := []struct {
		name string
		body string
		want *Profile
	}{
		{"personal", personalProfileBody, wantPersonalProfile},
		{"corporate", corporateProfileBody, wantCorporateProfile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := startCaptureClient(t, http.StatusOK, tt.body)
			assertProfile(t, getProfile(t, client, profileID), tt.want)
		})
	}
}

func TestGetProfileLenientDecoding(t *testing.T) {
	body := `{"id":"p1","kind":"trust","name":"T","state":"frozen","details":{"state":"archived"},
	"form":{"state":"draft"},"verifications":[{"kind":"selfie","state":"expired"}],
	"meta":{"reason":"r","reasonCode":"sanctions"},"tier":"gold"}`
	want := &Profile{
		ID:            "p1",
		Kind:          "trust",
		Name:          "T",
		State:         "frozen",
		Details:       ProfileSection{State: "archived"},
		Form:          ProfileSection{State: "draft"},
		Verifications: []ProfileVerification{{Kind: "selfie", State: "expired"}},
		Meta:          ProfileMeta{Reason: "r", ReasonCode: "sanctions"},
	}
	client, _ := startCaptureClient(t, http.StatusOK, body)
	assertProfile(t, getProfile(t, client, "p1"), want)
}

func TestGetProfileEscapesID(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, personalProfileBody)
	getProfile(t, client, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/profiles/..%2Fauth%2Fcontext"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetProfileEmptyID(t *testing.T) {
	for _, id := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.GetProfile(t.Context(), id)
		assertNilProfile(t, got)
		if err == nil || err.Error() != "monerium: GetProfile needs a profile ID" {
			t.Errorf("GetProfile(%q) error = %v, want %q", id, err, "monerium: GetProfile needs a profile ID")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("GetProfile(%q) sent %d requests, want 0", id, calls)
		}
	}
}

func TestGetProfileNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Profile not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.GetProfile(t.Context(), profileID)
	assertNilProfile(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/profiles/"+profileID {
		t.Errorf("APIError = %s %s, want GET /profiles/%s", apiErr.Method, apiErr.Path, profileID)
	}
}

// assertProfile checks that got equals want.
func assertProfile(t *testing.T, got, want *Profile) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Profile = %+v, want %+v", got, want)
	}
}

// assertNilProfile checks that a failed call returned no profile.
func assertNilProfile(t *testing.T, got *Profile) {
	t.Helper()
	if got != nil {
		t.Errorf("Profile = %+v, want nil", got)
	}
}
