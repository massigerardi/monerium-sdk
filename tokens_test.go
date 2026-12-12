package monerium

import (
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// tokensBody is a 200 GET /tokens response: one token with numeric decimals,
// one with string decimals, one with values outside the documented sets and
// an unknown field.
const tokensBody = `[
	{
		"currency": "eur",
		"ticker": "EUR",
		"symbol": "EURe",
		"chain": "ethereum",
		"address": "0x3231cb76718cdef2155fc47b5286d82e6eda273f",
		"decimals": 18
	},
	{
		"currency": "usd",
		"ticker": "USD",
		"symbol": "USDe",
		"chain": "gnosis",
		"address": "0x20e694659536c6b46e4b8be8f6303ffcd8d1df69",
		"decimals": "6"
	},
	{
		"currency": "chf",
		"ticker": "CHF",
		"symbol": "CHFe",
		"chain": "unknown-chain",
		"address": "0x0000000000000000000000000000000000000001",
		"decimals": 2,
		"extra": {"nested": true}
	}
]`

// wantTokens is tokensBody decoded.
var wantTokens = []Token{
	{
		Currency: CurrencyEUR,
		Ticker:   TickerEUR,
		Symbol:   TokenSymbolEURe,
		Chain:    ChainEthereum,
		Address:  "0x3231cb76718cdef2155fc47b5286d82e6eda273f",
		Decimals: 18,
	},
	{
		Currency: CurrencyUSD,
		Ticker:   TickerUSD,
		Symbol:   TokenSymbolUSDe,
		Chain:    ChainGnosis,
		Address:  "0x20e694659536c6b46e4b8be8f6303ffcd8d1df69",
		Decimals: 6,
	},
	{
		Currency: Currency("chf"),
		Ticker:   Ticker("CHF"),
		Symbol:   TokenSymbol("CHFe"),
		Chain:    Chain("unknown-chain"),
		Address:  "0x0000000000000000000000000000000000000001",
		Decimals: 2,
	},
}

// listTokens calls ListTokens on client and fails the test on an error.
func listTokens(t *testing.T, client *Client) []Token {
	t.Helper()
	got, err := client.ListTokens(t.Context())
	if err != nil {
		t.Fatalf("ListTokens error = %v", err)
	}
	return got
}

func TestListTokensRequestShape(t *testing.T) {
	client, captured := startCaptureClient(t, http.StatusOK, tokensBody)
	listTokens(t, client)

	assertRequest(t, <-captured, wantRequest{
		method:        http.MethodGet,
		path:          "/tokens",
		authorization: "Bearer " + captureToken,
	})
}

func TestListTokensDecodesFixture(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, tokensBody)
	got := listTokens(t, client)
	if !reflect.DeepEqual(got, wantTokens) {
		t.Errorf("ListTokens = %+v, want %+v", got, wantTokens)
	}
}

func TestListTokensMissingOrNullDecimals(t *testing.T) {
	body := `[{"currency": "eur", "chain": "gnosis"}, {"currency": "eur", "chain": "gnosis", "decimals": null}]`
	client, _ := startCaptureClient(t, http.StatusOK, body)
	got := listTokens(t, client)
	want := []Token{
		{Currency: CurrencyEUR, Chain: ChainGnosis},
		{Currency: CurrencyEUR, Chain: ChainGnosis},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListTokens = %+v, want %+v", got, want)
	}
}

func TestListTokensInvalidDecimals(t *testing.T) {
	for _, decimals := range []string{`"18.5"`, `18.5`, `"abc"`, `""`, `true`, `{}`, `[]`, `-6`, `"-6"`, `"+6"`, `-0`, `"-0"`} {
		t.Run(decimals, func(t *testing.T) {
			body := `[{"currency": "eur", "chain": "gnosis", "decimals": ` + decimals + `}]`
			client, _ := startCaptureClient(t, http.StatusOK, body)

			got, err := client.ListTokens(t.Context())
			assertNilTokens(t, got)
			prefix := "monerium: GET /tokens: decode response: "
			if err == nil || !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("error = %v, want one starting with %q", err, prefix)
			}
		})
	}
}

func TestListTokensUnauthorized(t *testing.T) {
	body := `{"code":401,"status":"Unauthorized","message":"Not authorized"}`
	client, _ := startCaptureClient(t, http.StatusUnauthorized, body)

	got, err := client.ListTokens(t.Context())
	assertNilTokens(t, got)
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("error = %v, want one matching ErrUnauthorized", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want an *APIError", err)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/tokens" {
		t.Errorf("APIError = %s %s, want GET /tokens", apiErr.Method, apiErr.Path)
	}
}

func TestListTokensMalformedBody(t *testing.T) {
	client, _ := startCaptureClient(t, http.StatusOK, "not json")

	got, err := client.ListTokens(t.Context())
	assertNilTokens(t, got)
	prefix := "monerium: GET /tokens: decode response: "
	if err == nil || !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error = %v, want one starting with %q", err, prefix)
	}
}

// assertNilTokens checks that a failed call returned no tokens.
func assertNilTokens(t *testing.T, got []Token) {
	t.Helper()
	if got != nil {
		t.Errorf("ListTokens = %+v, want nil", got)
	}
}
