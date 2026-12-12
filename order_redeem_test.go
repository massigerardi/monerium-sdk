package monerium

import (
	"encoding/json"
	"testing"
	"time"
)

const (
	// redeemIBAN is the payout IBAN of the Monerium spec's message examples.
	redeemIBAN = "EE127310138155512606682602"
	// redeemWallet is the wallet address the RedeemOrder tests redeem from.
	redeemWallet = "0x59cFC8E5B4A3A1E1F1b6A2f5E7e0C9B1d2a3F4e5"
	// shortableIBAN is a checksum-valid IBAN, so ShortIBAN gives GB82...5432.
	shortableIBAN = "GB82WEST12345698765432"
	// zeroWidthIBAN is shortableIBAN with a U+200B zero-width space inside: it
	// is not valid, but its short form would still read GB82...5432.
	zeroWidthIBAN = "GB82WEST\u200b12345698765432"
)

// redeemAt is the time of the Monerium spec's message examples.
var redeemAt = time.Date(2024, time.July, 12, 12, 2, 49, 0, time.UTC)

func TestRedeemOrderMessage(t *testing.T) {
	specMessage := "Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z"
	tests := []struct {
		name  string
		order RedeemOrder
		want  string
	}{
		{
			"spec example",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1.23", IBAN: redeemIBAN, At: redeemAt},
			"Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z",
		},
		{
			"short IBAN form, checksum-valid IBAN",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1.23", IBAN: shortableIBAN, ShortIBAN: true, At: redeemAt},
			"Send EUR 1.23 to GB82...5432 at 2024-07-12T12:02:49Z",
		},
		{
			"short IBAN with a zero-width space",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1.23", IBAN: zeroWidthIBAN, ShortIBAN: true, At: redeemAt},
			"Send EUR 1.23 to GB82WEST\u200b12345698765432 at 2024-07-12T12:02:49Z",
		},
		{
			"short IBAN with a bad checksum",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1.23", IBAN: redeemIBAN, ShortIBAN: true, At: redeemAt},
			specMessage,
		},
		{
			"spec whole amount example",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1", IBAN: redeemIBAN, At: redeemAt},
			"Send EUR 1 to EE127310138155512606682602 at 2024-07-12T12:02:49Z",
		},
		{
			"spaced lowercase IBAN",
			RedeemOrder{Currency: CurrencyEUR, Amount: "1.23", IBAN: "ee12 7310 1381 5551 2606 6826 02", At: redeemAt},
			specMessage,
		},
		{
			"non-UTC time",
			RedeemOrder{
				Currency: CurrencyEUR, Amount: "1.23", IBAN: redeemIBAN,
				At: time.Date(2024, time.July, 12, 14, 2, 49, 0, time.FixedZone("CEST", 2*60*60)),
			},
			specMessage,
		},
		{
			"sub-second time",
			RedeemOrder{
				Currency: CurrencyEUR, Amount: "1.23", IBAN: redeemIBAN,
				At: redeemAt.Add(500 * time.Millisecond),
			},
			specMessage,
		},
		{
			"other currency",
			RedeemOrder{Currency: CurrencyGBP, Amount: "10.50", IBAN: redeemIBAN, At: redeemAt},
			"Send GBP 10.50 to EE127310138155512606682602 at 2024-07-12T12:02:49Z",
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

func TestRedeemOrderRequest(t *testing.T) {
	tests := []struct {
		name  string
		order RedeemOrder
		body  string
	}{
		{
			"individual without optional fields",
			RedeemOrder{
				Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "1.23",
				IBAN:    redeemIBAN,
				Details: CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
				At:      redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
				`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
				`"message":"Send EUR 1.23 to EE127310138155512606682602 at 2024-07-12T12:02:49Z","signature":"0xsig"}`,
		},
		{
			"corporation with optional fields",
			RedeemOrder{
				Address: redeemWallet, Chain: ChainGnosis, Currency: CurrencyEUR, Amount: "15000",
				IBAN:                 redeemIBAN,
				Details:              CounterpartDetails{CompanyName: "Acme ehf.", Country: "IS"},
				Memo:                 "Invoice 42",
				ReferenceNumber:      "RF18539007547034",
				SupportingDocumentID: "file-id-1",
				At:                   redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"gnosis","currency":"eur","amount":"15000",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
				`"details":{"companyName":"Acme ehf.","country":"IS"}},` +
				`"message":"Send EUR 15000 to EE127310138155512606682602 at 2024-07-12T12:02:49Z","signature":"0xsig",` +
				`"memo":"Invoice 42","referenceNumber":"RF18539007547034","supportingDocumentId":"file-id-1"}`,
		},
		{
			"short IBAN in message only",
			RedeemOrder{
				Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "1.23",
				IBAN:      "gb82 west 1234 5698 7654 32",
				ShortIBAN: true,
				Details:   CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
				At:        redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"GB82WEST12345698765432"},` +
				`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
				`"message":"Send EUR 1.23 to GB82...5432 at 2024-07-12T12:02:49Z","signature":"0xsig"}`,
		},
		{
			"zero-width IBAN in full in message and body",
			RedeemOrder{
				Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "1.23",
				IBAN:      zeroWidthIBAN,
				ShortIBAN: true,
				Details:   CounterpartDetails{FirstName: "Jane", LastName: "Doe", Country: "IS"},
				At:        redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1.23",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"GB82WEST\u200b12345698765432"},` +
				`"details":{"firstName":"Jane","lastName":"Doe","country":"IS"}},` +
				`"message":"Send EUR 1.23 to GB82WEST\u200b12345698765432 at 2024-07-12T12:02:49Z","signature":"0xsig"}`,
		},
		{
			"own account",
			RedeemOrder{
				Address: redeemWallet, Chain: ChainSepolia, Currency: CurrencyEUR, Amount: "1",
				IBAN:    redeemIBAN,
				Details: CounterpartDetails{Own: true},
				At:      redeemAt,
			},
			`{"kind":"redeem","address":"` + redeemWallet + `","chain":"sepolia","currency":"eur","amount":"1",` +
				`"counterpart":{"identifier":{"standard":"iban","iban":"EE127310138155512606682602"},` +
				`"details":{"own":true}},` +
				`"message":"Send EUR 1 to EE127310138155512606682602 at 2024-07-12T12:02:49Z","signature":"0xsig"}`,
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
