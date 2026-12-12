package monerium

import (
	"errors"
	"net/http"
	"testing"
)

// createdProfileID is the partner-supplied ID the CreateProfile tests send.
const createdProfileID = "7b1e2c3d-4a5b-11ef-9c8d-0242ac120003"

// createdProfileBody is a 201 POST /profiles response for a new personal
// profile, shaped like the OpenAPI create-profile example. It has no meta.
const createdProfileBody = `{
	"id": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"kind": "personal",
	"name": "Jane Doe",
	"state": "incomplete",
	"details": {"state": "incomplete"},
	"form": {"state": "incomplete"},
	"verifications": [
		{"kind": "idDocument", "state": "incomplete"},
		{"kind": "proofOfResidency", "state": "incomplete"}
	]
}`

// wantCreatedProfile is createdProfileBody decoded.
var wantCreatedProfile = &Profile{
	ID:      "4f079ef8-6d26-11eb-9bc8-acde48001122",
	Kind:    ProfileKindPersonal,
	Name:    "Jane Doe",
	State:   ProfileStateIncomplete,
	Details: ProfileSection{State: SectionStateIncomplete},
	Form:    ProfileSection{State: SectionStateIncomplete},
	Verifications: []ProfileVerification{
		{Kind: VerificationKindIDDocument, State: VerificationStateIncomplete},
		{Kind: VerificationKindProofOfResidency, State: VerificationStateIncomplete},
	},
}

// createProfile calls CreateProfile on client and fails the test on an error.
func createProfile(t *testing.T, client *Client, req CreateProfileRequest) *Profile {
	t.Helper()
	got, err := client.CreateProfile(t.Context(), req)
	if err != nil {
		t.Fatalf("CreateProfile error = %v", err)
	}
	return got
}

func TestCreateProfileRequestShape(t *testing.T) {
	tests := []struct {
		name string
		req  CreateProfileRequest
		body string
	}{
		{"without ID", CreateProfileRequest{Kind: ProfileKindPersonal}, `{"kind":"personal"}`},
		{
			"with ID", CreateProfileRequest{Kind: ProfileKindCorporate, ID: createdProfileID},
			`{"kind":"corporate","id":"` + createdProfileID + `"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusCreated, createdProfileBody)
			createProfile(t, client, tt.req)

			assertRequest(t, <-captured, wantRequest{
				method:        http.MethodPost,
				path:          "/profiles",
				authorization: "Bearer " + captureToken,
				contentType:   "application/json",
				body:          tt.body,
			})
		})
	}
}

func TestCreateProfileDecodesResponse(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusCreated, createdProfileBody)
	assertProfile(t, createProfile(t, client, CreateProfileRequest{Kind: ProfileKindPersonal}), wantCreatedProfile)
}

func TestCreateProfileConflict(t *testing.T) {
	req := CreateProfileRequest{Kind: ProfileKindPersonal, ID: createdProfileID}

	t.Run("APIError", func(t *testing.T) {
		body := `{"code":409,"status":"Conflict","message":"Profile already exists"}`
		client, _ := startCaptureClient(t, http.StatusConflict, body)

		got, err := client.CreateProfile(t.Context(), req)
		assertNilProfile(t, got)
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("error = %v, want an *APIError", err)
		}
		if apiErr.StatusCode != http.StatusConflict {
			t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusConflict)
		}
		if want := "Profile already exists"; apiErr.Message != want {
			t.Errorf("Message = %q, want %q", apiErr.Message, want)
		}
		if apiErr.Method != http.MethodPost || apiErr.Path != "/profiles" {
			t.Errorf("APIError = %s %s, want POST /profiles", apiErr.Method, apiErr.Path)
		}
	})

	t.Run("sent once", func(t *testing.T) {
		srv, requests := startStatusServer(t, http.StatusConflict)
		client := newServerClient(t, srv.URL)

		got, err := client.CreateProfile(t.Context(), req)
		assertNilProfile(t, got)
		if err == nil {
			t.Error("CreateProfile error = nil, want a 409 error")
		}
		assertCount(t, "requests", requests, 1)
	})
}
