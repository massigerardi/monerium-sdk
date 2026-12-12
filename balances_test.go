package monerium

import (
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// balancesAddress is the wallet address the GetBalances tests ask for.
const balancesAddress = "0x59cFC408d310697f9D3598e1BE75B0157a072407"

// balancesBody is a 200 GET /balances/{chain}/{address} response with a
// currency outside the documented set and an unknown field.
const balancesBody = `{
	"address": "0x59cFC408d310697f9D3598e1BE75B0157a072407",
	"chain": "sepolia",
	"balances": [
		{"currency": "eur", "amount": "1000.10"},
		{"currency": "chf", "amount": "0.000000000000000001"}
	],
	"extra": true
}`

// wantBalances is balancesBody decoded.
var wantBalances = &AddressBalances{
	Address: balancesAddress,
	Chain:   ChainSepolia,
	Balances: []Balance{
		{Currency: CurrencyEUR, Amount: "1000.10"},
		{Currency: Currency("chf"), Amount: "0.000000000000000001"},
	},
}

// getBalances calls GetBalances on client and fails the test on an error.
func getBalances(t *testing.T, client *Client, chain Chain, address string, currencies ...Currency) *AddressBalances {
	t.Helper()
	got, err := client.GetBalances(t.Context(), chain, address, currencies...)
	if err != nil {
		t.Fatalf("GetBalances error = %v", err)
	}
	return got
}

func TestGetBalancesRequestShape(t *testing.T) {
	tests := []struct {
		name       string
		currencies []Currency
		query      url.Values
	}{
		{"no currencies", nil, nil},
		{"one currency", []Currency{CurrencyUSD}, url.Values{"currency": {"usd"}}},
		{
			"several currencies",
			[]Currency{CurrencyEUR, CurrencyUSD, CurrencyGBP},
			url.Values{"currency": {"eur", "usd", "gbp"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, captured := startCaptureClient(t, http.StatusOK, balancesBody)
			getBalances(t, client, ChainSepolia, balancesAddress, tt.currencies...)

			assertRequest(t, <-captured, wantRequest{
				method:        http.MethodGet,
				path:          "/balances/sepolia/" + balancesAddress,
				query:         tt.query,
				authorization: "Bearer " + captureToken,
			})
		})
	}
}

func TestGetBalancesDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, balancesBody)
	got := getBalances(t, client, ChainSepolia, balancesAddress)
	if !reflect.DeepEqual(got, wantBalances) {
		t.Errorf("GetBalances = %+v, want %+v", got, wantBalances)
	}
}

func TestGetBalancesEscapesPath(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, balancesBody)
	getBalances(t, client, ChainSepolia, "../auth/context")

	if got, want := (<-captured).url.EscapedPath(), "/balances/sepolia/..%2Fauth%2Fcontext"; got != want {
		t.Errorf("escaped path = %q, want %q", got, want)
	}
}

func TestGetBalancesBlankChainOrAddress(t *testing.T) {
	const needsChain, needsAddress = "monerium: GetBalances needs a chain", "monerium: GetBalances needs an address"
	tests := []struct {
		chain   Chain
		address string
		want    string
	}{
		{"", balancesAddress, needsChain},
		{"  \t", balancesAddress, needsChain},
		{".", balancesAddress, needsChain},
		{"..", balancesAddress, needsChain},
		{ChainSepolia, "", needsAddress},
		{ChainSepolia, " ", needsAddress},
		{ChainSepolia, ".", needsAddress},
		{ChainSepolia, "..", needsAddress},
	}
	for _, tt := range tests {
		srv, requests := startCountingServer(t)
		client := newServerClient(t, srv.URL)

		got, err := client.GetBalances(t.Context(), tt.chain, tt.address)
		assertNilBalances(t, got)
		if err == nil || err.Error() != tt.want {
			t.Errorf("GetBalances(%q, %q) error = %v, want %q", tt.chain, tt.address, err, tt.want)
		}
		if calls := requests.Load(); calls != 0 {
			t.Errorf("GetBalances(%q, %q) sent %d requests, want 0", tt.chain, tt.address, calls)
		}
	}
}

func TestGetBalancesUnauthorized(t *testing.T) {
	body := `{"code":401,"status":"Unauthorized","message":"Not authorized"}`
	client, _ := startCaptureClient(t, http.StatusUnauthorized, body)

	got, err := client.GetBalances(t.Context(), ChainSepolia, balancesAddress)
	assertNilBalances(t, got)
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("error = %v, want one matching ErrUnauthorized", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if want := "/balances/sepolia/" + balancesAddress; apiErr.Method != http.MethodGet || apiErr.Path != want {
		t.Errorf("APIError = %s %s, want GET %s", apiErr.Method, apiErr.Path, want)
	}
}

func TestGetBalancesMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.GetBalances(t.Context(), ChainSepolia, balancesAddress)
	assertNilBalances(t, got)
	prefix := "monerium: GET /balances/sepolia/" + balancesAddress + ": decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

// assertNilBalances checks that a failed call returned no balances.
func assertNilBalances(t *testing.T, got *AddressBalances) {
	t.Helper()
	if got != nil {
		t.Errorf("GetBalances = %+v, want nil", got)
	}
}
