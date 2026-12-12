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
	// addressProfileID is the profile the address tests filter by.
	addressProfileID = "4f079ef8-6d26-11eb-9bc8-acde48001122"
	// walletAddress is the wallet address the GetAddress tests ask for.
	walletAddress = "0x59cFC408d310697f9D3598e1BE75B0157a072407"
)

// addressBody is a GET /addresses/{address} response shaped like the
// OpenAPI AddressObject example.
const addressBody = `{
	"profile": "4f079ef8-6d26-11eb-9bc8-acde48001122",
	"address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	"chains": ["ethereum", "polygon", "gnosis"]
}`

// wantAddress is addressBody decoded.
var wantAddress = &Address{
	Profile: addressProfileID,
	Address: walletAddress,
	Chains:  []Chain{ChainEthereum, ChainPolygon, ChainGnosis},
}

// addressListBody is a GET /addresses response with two addresses, an
// unknown chain and unknown top-level and item fields.
const addressListBody = `{"addresses": [
	{"profile": "4f079ef8-6d26-11eb-9bc8-acde48001122", "address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	 "chains": ["ethereum", "polygon", "gnosis"]},
	{"profile": "4f079ef8-6d26-11eb-9bc8-acde48001122", "address": "0x1111111111111111111111111111111111111111",
	 "chains": ["sepolia", "futurechain"], "label": "cold wallet"}
], "total": 2}`

// wantAddressList is addressListBody decoded.
var wantAddressList = []Address{
	{Profile: addressProfileID, Address: walletAddress, Chains: []Chain{ChainEthereum, ChainPolygon, ChainGnosis}},
	{Profile: addressProfileID, Address: "0x1111111111111111111111111111111111111111", Chains: []Chain{ChainSepolia, "futurechain"}},
}

// getAddress calls GetAddress on client and fails the test on an error.
func getAddress(t *testing.T, client *Client, address string) *Address {
	t.Helper()
	got, err := client.GetAddress(t.Context(), address)
	if err != nil {
		t.Fatalf("GetAddress error = %v", err)
	}
	return got
}

// listAddresses calls ListAddresses on client and fails the test on an error.
func listAddresses(t *testing.T, client *Client, opts *ListAddressesOptions) []Address {
	t.Helper()
	got, err := client.ListAddresses(t.Context(), opts)
	if err != nil {
		t.Fatalf("ListAddresses error = %v", err)
	}
	return got
}

func TestListAddressesRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, addressListBody)
	listAddresses(t, client, nil)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/addresses",
		authorization: "Bearer " + captureToken,
	})
}

func TestListAddressesFiltered(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, addressListBody)
	listAddresses(t, client, &ListAddressesOptions{Profile: addressProfileID, Chain: ChainSepolia})

	got := <-captured
	assertRequest(t, got, wantRequest{
		method:        http.MethodGet,
		path:          "/addresses",
		query:         url.Values{"profile": {addressProfileID}, "chain": {"sepolia"}},
		authorization: "Bearer " + captureToken,
	})
	if want := "chain=sepolia&profile=" + addressProfileID; got.url.RawQuery != want {
		t.Errorf("query = %q, want %q", got.url.RawQuery, want)
	}
}

func TestListAddressesEmptyOptions(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, addressListBody)
	listAddresses(t, client, &ListAddressesOptions{})
	assertQuery(t, (<-captured).url, nil)
}

func TestListAddressesDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, addressListBody)
	if got := listAddresses(t, client, nil); !reflect.DeepEqual(got, wantAddressList) {
		t.Errorf("ListAddresses = %+v, want %+v", got, wantAddressList)
	}
}

func TestListAddressesMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListAddresses(t.Context(), nil)
	if got != nil {
		t.Errorf("ListAddresses = %+v, want nil", got)
	}
	prefix := "monerium: GET /addresses: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

func TestGetAddressRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, addressBody)
	getAddress(t, client, walletAddress)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/addresses/" + walletAddress,
		authorization: "Bearer " + captureToken,
	})
}

func TestGetAddressDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, addressBody)
	if got := getAddress(t, client, walletAddress); !reflect.DeepEqual(got, wantAddress) {
		t.Errorf("GetAddress = %+v, want %+v", got, wantAddress)
	}
}

func TestGetAddressEscapesAddress(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, addressBody)
	getAddress(t, client, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/addresses/..%2Fauth%2Fcontext"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetAddressEmptyAddress(t *testing.T) {
	for _, address := range []string{"", "  \t", ".", ".."} {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.GetAddress(t.Context(), address)
		assertNilAddress(t, got)
		if err == nil || err.Error() != "monerium: GetAddress needs an address" {
			t.Errorf("GetAddress(%q) error = %v, want %q", address, err, "monerium: GetAddress needs an address")
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("GetAddress(%q) sent %d requests, want 0", address, calls)
		}
	}
}

func TestGetAddressNotFound(t *testing.T) {
	body := `{"code":404,"status":"Not Found","message":"Address not found"}`
	client, _ := startCaptureClient(t, http.StatusNotFound, body)

	got, err := client.GetAddress(t.Context(), walletAddress)
	assertNilAddress(t, got)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want one matching ErrNotFound", err)
	}
}

// assertNilAddress checks that a failed call returned no address.
func assertNilAddress(t *testing.T, got *Address) {
	t.Helper()
	if got != nil {
		t.Errorf("Address = %+v, want nil", got)
	}
}
