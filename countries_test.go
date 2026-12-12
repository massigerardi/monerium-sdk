package monerium

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// countryListBody is a 200 GET /countries response with one risk value
// outside the documented set.
const countryListBody = `{
	"countries": [
		{"name": "France", "code": "FR", "nationality": "low", "residency": "medium"},
		{"name": "Germany", "code": "DE", "nationality": "unknown-tier", "residency": "prohibited"}
	],
	"total": 2
}`

// wantCountryList is countryListBody decoded.
var wantCountryList = []Country{
	{Name: "France", Code: "FR", Nationality: CountryRiskLow, Residency: CountryRiskMedium},
	{Name: "Germany", Code: "DE", Nationality: CountryRisk("unknown-tier"), Residency: CountryRiskProhibited},
}

// listCountries calls ListCountries and fails the test on error.
func listCountries(t *testing.T, client *Client) []Country {
	t.Helper()
	got, err := client.ListCountries(t.Context())
	if err != nil {
		t.Fatalf("ListCountries error = %v", err)
	}
	return got
}

func TestListCountriesRequestShape(t *testing.T) {
	srv, captured := startCaptureServer(t, http.StatusOK, countryListBody)
	listCountries(t, newServerClient(t, srv.URL))

	assertRequest(t, <-captured, wantRequest{
		method: http.MethodGet,
		path:   "/countries",
	})
}

func TestListCountriesWithToken(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, countryListBody)
	listCountries(t, client)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/countries",
		authorization: "Bearer " + captureToken,
	})
}

func TestListCountriesDecodesFixture(t *testing.T) {
	srv, _ := startCaptureServer(t, http.StatusOK, countryListBody)
	got := listCountries(t, newServerClient(t, srv.URL))
	if !reflect.DeepEqual(got, wantCountryList) {
		t.Errorf("ListCountries = %+v, want %+v", got, wantCountryList)
	}
}

func TestListCountriesAPIError(t *testing.T) {
	body := `{"code":500,"status":"Internal Server Error","message":"Something went wrong"}`
	srv, _ := startCaptureServer(t, http.StatusInternalServerError, body)

	got, err := newServerClient(t, srv.URL).ListCountries(t.Context())
	if got != nil {
		t.Errorf("ListCountries = %+v, want nil", got)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/countries" {
		t.Errorf("APIError = %s %s, want GET /countries", apiErr.Method, apiErr.Path)
	}
}
