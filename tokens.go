package monerium

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// Ticker is the ticker of a currency Monerium issues tokens for, such as
// "EUR". The set is open: tickers Monerium adds later decode unchanged, so
// keep a default branch when switching on a Ticker. The constants reflect
// the values observed on 2026-12-12.
type Ticker string

const (
	// TickerEUR is the euro ticker.
	TickerEUR Ticker = "EUR"
	// TickerGBP is the British pound ticker.
	TickerGBP Ticker = "GBP"
	// TickerUSD is the US dollar ticker.
	TickerUSD Ticker = "USD"
	// TickerISK is the Icelandic króna ticker.
	TickerISK Ticker = "ISK"
)

// TokenSymbol is the symbol of a Monerium token, such as "EURe". The set is
// open: symbols Monerium adds later decode unchanged, so keep a default
// branch when switching on a TokenSymbol. The constants reflect the values
// observed on 2026-12-12.
type TokenSymbol string

const (
	// TokenSymbolEURe is the symbol of the euro token.
	TokenSymbolEURe TokenSymbol = "EURe"
	// TokenSymbolGBPe is the symbol of the British pound token.
	TokenSymbolGBPe TokenSymbol = "GBPe"
	// TokenSymbolUSDe is the symbol of the US dollar token.
	TokenSymbolUSDe TokenSymbol = "USDe"
	// TokenSymbolISKe is the symbol of the Icelandic króna token.
	TokenSymbolISKe TokenSymbol = "ISKe"
)

// Token is a token Monerium supports on one chain, as returned by
// [Client.ListTokens].
type Token struct {
	// Currency is the currency the token represents, such as "eur".
	Currency Currency `json:"currency"`
	// Ticker is the currency's ticker, such as "EUR".
	Ticker Ticker `json:"ticker"`
	// Symbol is the token's symbol, such as "EURe".
	Symbol TokenSymbol `json:"symbol"`
	// Chain is the chain the token is deployed on.
	Chain Chain `json:"chain"`
	// Address is the token contract address on Chain.
	Address string `json:"address"`
	// Decimals is the number of decimals of the token contract, a
	// non-negative integer. Monerium may send it as a JSON number or as a
	// string; both decode to an int.
	Decimals int `json:"decimals"`
}

// UnmarshalJSON decodes a token, accepting decimals as a JSON number or as a
// string holding a non-negative base-10 integer written only with digits. A
// signed or negative decimals returns an error. A missing or null decimals
// gives 0.
func (t *Token) UnmarshalJSON(data []byte) error {
	type plainToken Token
	var raw struct {
		plainToken
		Decimals json.RawMessage `json:"decimals"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	decimals, err := parseDecimals(raw.Decimals)
	if err != nil {
		return err
	}
	*t = Token(raw.plainToken)
	t.Decimals = decimals
	return nil
}

// parseDecimals returns the integer in raw, a JSON number or a JSON string
// made only of ASCII digits, at least one. A sign, such as in -6 or "+6",
// returns an error. An empty or null raw gives 0.
func parseDecimals(raw json.RawMessage) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	text := string(raw)
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return 0, err
		}
	}
	if !isDigits(text) {
		return 0, fmt.Errorf("token decimals %s is not a non-negative integer", raw)
	}
	decimals, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("token decimals %s is not an integer", raw)
	}
	return decimals, nil
}

// ListTokens calls GET /tokens and returns the tokens Monerium supports, one
// per currency and chain, with each token's contract address and decimals. A
// non-2xx response returns an [*APIError].
func (c *Client) ListTokens(ctx context.Context) ([]Token, error) {
	var out []Token
	if err := c.do(ctx, http.MethodGet, "/tokens", nil, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
