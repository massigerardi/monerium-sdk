package monerium

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Balance is the balance of one currency at an address.
type Balance struct {
	// Currency is the currency of the balance, such as "eur".
	Currency Currency `json:"currency"`
	// Amount is the balance exactly as Monerium sent it.
	Amount Amount `json:"amount"`
}

// AddressBalances is the balances of an address on a chain, as returned by
// [Client.GetBalances].
type AddressBalances struct {
	// Address is the wallet address the balances belong to.
	Address string `json:"address"`
	// Chain is the chain the balances are on.
	Chain Chain `json:"chain"`
	// Balances holds one entry per requested currency.
	Balances []Balance `json:"balances"`
}

// GetBalances calls GET /balances/{chain}/{address} and returns the balances
// of address on chain. Pass currencies to ask for specific currencies; with
// none Monerium returns only eur. The chain, address and currencies are sent
// exactly as given. GetBalances returns an error without any network I/O when
// chain or address is blank. A non-2xx response returns an [*APIError].
func (c *Client) GetBalances(ctx context.Context, chain Chain, address string, currencies ...Currency) (*AddressBalances, error) {
	if strings.TrimSpace(string(chain)) == "" {
		return nil, errors.New("monerium: GetBalances needs a chain")
	}
	if strings.TrimSpace(address) == "" {
		return nil, errors.New("monerium: GetBalances needs an address")
	}
	path := "/balances/" + url.PathEscape(string(chain)) + "/" + url.PathEscape(address)
	var out AddressBalances
	if err := c.do(ctx, http.MethodGet, path, currencyQuery(currencies), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// currencyQuery returns one currency query value per element of currencies,
// in order. With no currencies it is empty, so no query string is sent.
func currencyQuery(currencies []Currency) url.Values {
	query := url.Values{}
	for _, currency := range currencies {
		query.Add("currency", string(currency))
	}
	return query
}
