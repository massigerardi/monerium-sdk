package monerium

import (
	"encoding/json"
	"testing"
)

// enumFields holds one field of every open enum type.
type enumFields struct {
	Chain        Chain        `json:"chain"`
	Currency     Currency     `json:"currency"`
	ProfileState ProfileState `json:"profileState"`
	OrderState   OrderState   `json:"orderState"`
	IBANState    IBANState    `json:"ibanState"`
}

func TestEnumsDecodeUnknownValues(t *testing.T) {
	tests := []struct {
		name string
		body string
		want enumFields
	}{
		{
			name: "unknown values",
			body: `{"chain":"zksync","currency":"chf","profileState":"frozen","orderState":"cancelled","ibanState":"suspended"}`,
			want: enumFields{"zksync", "chf", "frozen", "cancelled", "suspended"},
		},
		{
			name: "known values",
			body: `{"chain":"arbitrumsepolia","currency":"eur","profileState":"approved","orderState":"processed","ibanState":"requested"}`,
			want: enumFields{ChainArbitrumSepolia, CurrencyEUR, ProfileStateApproved, OrderStateProcessed, IBANStateRequested},
		},
	}
	for _, tt := range tests {
		var decoded enumFields
		if err := json.Unmarshal([]byte(tt.body), &decoded); err != nil {
			t.Fatalf("%s: Unmarshal error = %v", tt.name, err)
		}
		if decoded != tt.want {
			t.Errorf("%s: decoded = %+v, want %+v", tt.name, decoded, tt.want)
		}
		encoded, err := json.Marshal(decoded)
		if err != nil {
			t.Fatalf("%s: Marshal error = %v", tt.name, err)
		}
		if string(encoded) != tt.body {
			t.Errorf("%s: Marshal = %s, want %s", tt.name, encoded, tt.body)
		}
	}
}
