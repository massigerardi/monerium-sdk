package monerium

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

const (
	// ibanProfileID is the profile the IBAN tests filter by.
	ibanProfileID = "4f079ef8-6d26-11eb-9bc8-acde48001122"
	// detailsIBAN is the normalized IBAN the GetIBAN tests ask for.
	detailsIBAN IBAN = "EE127310138155512606682602"
)

// ibanDetailsBody is a GET /ibans/{iban} response shaped like the OpenAPI
// IBANObject, plus the state the iban.updated webhook sends.
const ibanDetailsBody = `{
	"iban": "EE127310138155512606682602",
	"name": "Jane Doe",
	"bic": "EAPFESM2XXX",
	"profile": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	"chain": "ethereum",
	"state": "approved"
}`

// wantIBANDetails is ibanDetailsBody decoded.
var wantIBANDetails = &IBANDetails{
	IBAN:    detailsIBAN,
	Name:    "Jane Doe",
	BIC:     "EAPFESM2XXX",
	Profile: ibanProfileID,
	Address: "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	Chain:   ChainEthereum,
	State:   IBANStateApproved,
}

// ibanListBody is a GET /ibans response with two IBANs, one spaced as in
// Monerium's iban.updated example, one with an unknown chain and state, and
// unknown top-level and item fields.
const ibanListBody = `{"ibans": [
	{"iban": "IS53 5615 1329 5713 7808 3320 63", "name": "Jane Doe", "bic": "EAPFESM2XXX",
	 "profile": "4f079ef8-6d26-11eb-9bc8-acde48001122", "address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	 "chain": "ethereum", "state": "approved"},
	{"iban": "EE127310138155512606682602", "name": "Acme Ltd", "bic": "EAPFESM2XXX",
	 "profile": "4f079ef8-6d26-11eb-9bc8-acde48001122", "address": "0x1111111111111111111111111111111111111111",
	 "chain": "futurechain", "state": "frozen", "label": "treasury"}
], "total": 2}`

// wantIBANList is ibanListBody decoded.
var wantIBANList = []IBANDetails{
	{
		IBAN: "IS53 5615 1329 5713 7808 3320 63", Name: "Jane Doe", BIC: "EAPFESM2XXX", Profile: ibanProfileID,
		Address: "0x59cFC408d310697f9D3598e1BE75B0157a072407", Chain: ChainEthereum, State: IBANStateApproved,
	},
	{
		IBAN: detailsIBAN, Name: "Acme Ltd", BIC: "EAPFESM2XXX", Profile: ibanProfileID,
		Address: "0x1111111111111111111111111111111111111111", Chain: "futurechain", State: "frozen",
	},
}

// getIBAN calls GetIBAN on client and fails the test on an error.
func getIBAN(t *testing.T, client *Client, iban IBAN) *IBANDetails {
	t.Helper()
	got, err := client.GetIBAN(t.Context(), iban)
	if err != nil {
		t.Fatalf("GetIBAN error = %v", err)
	}
	return got
}

// listIBANs calls ListIBANs on client and fails the test on an error.
func listIBANs(t *testing.T, client *Client, opts *ListIBANsOptions) []IBANDetails {
	t.Helper()
	got, err := client.ListIBANs(t.Context(), opts)
	if err != nil {
		t.Fatalf("ListIBANs error = %v", err)
	}
	return got
}

func TestListIBANsRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanListBody)
	listIBANs(t, client, nil)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/ibans",
		authorization: "Bearer " + captureToken,
	})
}

func TestListIBANsFiltered(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanListBody)
	listIBANs(t, client, &ListIBANsOptions{Profile: ibanProfileID, Chain: ChainSepolia})

	got := <-captured
	assertRequest(t, got, wantRequest{
		method:        http.MethodGet,
		path:          "/ibans",
		query:         url.Values{"profile": {ibanProfileID}, "chain": {"sepolia"}},
		authorization: "Bearer " + captureToken,
	})
	if want := "chain=sepolia&profile=" + ibanProfileID; got.url.RawQuery != want {
		t.Errorf("query = %q, want %q", got.url.RawQuery, want)
	}
}

func TestListIBANsEmptyOptions(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanListBody)
	listIBANs(t, client, &ListIBANsOptions{})
	assertQuery(t, (<-captured).url, nil)
}

func TestListIBANsDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, ibanListBody)
	if got := listIBANs(t, client, nil); !reflect.DeepEqual(got, wantIBANList) {
		t.Errorf("ListIBANs = %+v, want %+v", got, wantIBANList)
	}
}

func TestListIBANsMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListIBANs(t.Context(), nil)
	if got != nil {
		t.Errorf("ListIBANs = %+v, want nil", got)
	}
	prefix := "monerium: GET /ibans: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestGetIBANRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanDetailsBody)
	getIBAN(t, client, detailsIBAN)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/ibans/" + string(detailsIBAN),
		authorization: "Bearer " + captureToken,
	})
}

func TestGetIBANDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, ibanDetailsBody)
	if got := getIBAN(t, client, detailsIBAN); !reflect.DeepEqual(got, wantIBANDetails) {
		t.Errorf("GetIBAN = %+v, want %+v", got, wantIBANDetails)
	}
}

func TestGetIBANNormalizesIBAN(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanDetailsBody)
	getIBAN(t, client, "ee12 7310 1381 5551 2606 6826 02")

	if got, want := (<-captured).url.EscapedPath(), "/ibans/EE127310138155512606682602"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetIBANEscapesIBAN(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, ibanDetailsBody)
	getIBAN(t, client, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/ibans/..%2FAUTH%2FCONTEXT"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetIBANEmptyIBAN(t *testing.T) {
	for _, iban := range []IBAN{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.GetIBAN(t.Context(), iban)
		assertNilIBANDetails(t, got)
		if err == nil || err.Error() != "monerium: GetIBAN needs an IBAN" {
			t.Errorf("GetIBAN(%q) error = %v, want %q", iban, err, "monerium: GetIBAN needs an IBAN")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("GetIBAN(%q) sent %d requests, want 0", iban, calls)
		}
	}
}

func TestGetIBANNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"IBAN not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.GetIBAN(t.Context(), detailsIBAN)
	assertNilIBANDetails(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}

// assertNilIBANDetails checks that a failed call returned no IBAN details.
func assertNilIBANDetails(t *testing.T, got *IBANDetails) {
	t.Helper()
	if got != nil {
		t.Errorf("IBANDetails = %+v, want nil", got)
	}
}
