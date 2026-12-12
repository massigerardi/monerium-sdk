package monerium

import (
	"encoding/json"
	"testing"
	"time"
)

// crossChainRecipient is the recipient address of the Monerium spec's
// cross-chain message examples.
const crossChainRecipient = "0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760"

func TestCrossChainOrderMessage(t *testing.T) {
	specMessage := "Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z"
	tests := []struct {
		name  string
		order CrossChainOrder
		want  string
	}{
		{
			"spec example",
			CrossChainOrder{
				Currency: CurrencyEUR, Amount: "1.23", ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				At: redeemAt,
			},
			"Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z",
		},
		{
			"spec whole amount example",
			CrossChainOrder{
				Currency: CurrencyEUR, Amount: "1", ToAddress: crossChainRecipient, ToChain: ChainGnosis,
				At: redeemAt,
			},
			"Send EUR 1 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on gnosis at 2024-07-12T12:02:49Z",
		},
		{
			"non-UTC time",
			CrossChainOrder{
				Currency: CurrencyEUR, Amount: "1.23", ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				At: time.Date(2024, time.July, 12, 14, 2, 49, 0, time.FixedZone("CEST", 2*60*60)),
			},
			specMessage,
		},
		{
			"sub-second time",
			CrossChainOrder{
				Currency: CurrencyEUR, Amount: "1.23", ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				At: redeemAt.Add(500 * time.Millisecond),
			},
			specMessage,
		},
		{
			"other currency",
			CrossChainOrder{
				Currency: CurrencyGBP, Amount: "10.50", ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				At: redeemAt,
			},
			"Send GBP 10.50 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z",
		},
		{
			"unknown chain",
			CrossChainOrder{
				Currency: CurrencyEUR, Amount: "1.23", ToAddress: crossChainRecipient, ToChain: Chain("newchain"),
				At: redeemAt,
			},
			"Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on newchain at 2024-07-12T12:02:49Z",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.order.Message(); got != tt.want {
				t.Errorf("Message() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCrossChainOrderRequest(t *testing.T) {
	tests := []struct {
		name  string
		order CrossChainOrder
		body  string
	}{
		{
			"minimal",
			CrossChainOrder{
				Address: redeemWallet, Chain: ChainGnosis, Currency: CurrencyEUR, Amount: "1.23",
				ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				At: redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"gnosis","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"chain","address":"0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760","chain":"ethereum"}},` +
				`"message":"Send EUR 1.23 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z",` +
				`"signature":"0xsig"}`,
		},
		{
			"with optional fields",
			CrossChainOrder{
				Address: redeemWallet, Chain: ChainGnosis, Currency: CurrencyEUR, Amount: "15000",
				ToAddress: crossChainRecipient, ToChain: ChainEthereum,
				Memo:                 "Invoice 42",
				SupportingDocumentID: "file-id-1",
				At:                   redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"gnosis","currency":"eur","amount":"15000",` +
				`"counterpart":{"identifier":{"standard":"chain","address":"0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760","chain":"ethereum"}},` +
				`"message":"Send EUR 15000 to 0x4B4c34f35b0Bb9Af56418FAdD4677ce45ADF7760 on ethereum at 2024-07-12T12:02:49Z",` +
				`"signature":"0xsig","memo":"Invoice 42","supportingDocumentId":"file-id-1"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.order.Request("0xsig")
			if req.Message != tt.order.Message() {
				t.Errorf("Request().Message = %q, want Message() %q", req.Message, tt.order.Message())
			}
			got, err := json.Marshal(req)
			if err != nil {
				t.Fatalf("json.Marshal error = %v", err)
			}
			assertJSONBody(t, string(got), tt.body)
		})
	}
}
