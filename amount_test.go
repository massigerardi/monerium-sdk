package monerium

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

func TestParseAmount(t *testing.T) {
	valid := []string{"0", "1", "1.0", "1.23", "007", "1000000.123456789012345678"}
	for _, input := range valid {
		got, err := ParseAmount(input)
		if err != nil {
			t.Errorf("ParseAmount(%q) error = %v, want nil", input, err)
		}
		if got != Amount(input) {
			t.Errorf("ParseAmount(%q) = %q, want the input unchanged", input, got)
		}
	}
	invalid := []string{"", "-1", "+1", " 1", "1 ", "1e3", "1.", ".5", "1,5", "1/3", "NaN", "0x10", "1.2.3", "١"}
	for _, input := range invalid {
		got, err := ParseAmount(input)
		if err == nil || !strings.HasPrefix(err.Error(), "monerium: ") {
			t.Errorf("ParseAmount(%q) error = %v, want an error starting with monerium: ", input, err)
		}
		if got != "" {
			t.Errorf("ParseAmount(%q) = %q, want empty", input, got)
		}
	}
}

func TestAmountRat(t *testing.T) {
	tests := []struct {
		amount Amount
		want   *big.Rat
	}{
		{"1.23", big.NewRat(123, 100)},
		{"0", big.NewRat(0, 1)},
		{"007", big.NewRat(7, 1)},
		{"0.000000000000000001", big.NewRat(1, 1_000_000_000_000_000_000)},
		{"1e3", nil},
		{"1/3", nil},
		{"0x10", nil},
		{"-1", nil},
		{"", nil},
	}
	for _, tt := range tests {
		got := tt.amount.Rat()
		if tt.want == nil {
			if got != nil {
				t.Errorf("Amount(%q).Rat() = %v, want nil", tt.amount, got)
			}
			continue
		}
		if got == nil || got.Cmp(tt.want) != 0 {
			t.Errorf("Amount(%q).Rat() = %v, want %v", tt.amount, got, tt.want)
		}
	}
}

func TestAmountFromRat(t *testing.T) {
	twoPow64 := new(big.Int).Lsh(big.NewInt(1), 64)
	tests := []struct {
		name     string
		rat      *big.Rat
		decimals int
		want     Amount
	}{
		{"three halves", big.NewRat(3, 2), 2, "1.50"},
		{"one third", big.NewRat(1, 3), 2, "0.33"},
		{"one eighth rounds half away from zero", big.NewRat(1, 8), 2, "0.13"},
		{"integer with zero decimals", big.NewRat(5, 1), 0, "5"},
		{"negative decimals", big.NewRat(5, 2), -1, "3"},
		{"2^64 with 18 decimals", new(big.Rat).SetInt(twoPow64), 18, "18446744073709551616.000000000000000000"},
		{"2^64 wei", new(big.Rat).SetFrac(twoPow64, big.NewInt(1_000_000_000_000_000_000)), 18, "18.446744073709551616"},
	}
	for _, tt := range tests {
		if got := AmountFromRat(tt.rat, tt.decimals); got != tt.want {
			t.Errorf("%s: AmountFromRat(%v, %d) = %q, want %q", tt.name, tt.rat, tt.decimals, got, tt.want)
		}
	}
}

func TestAmountJSONRoundTrip(t *testing.T) {
	const body = `{"amount":"1000.10"}`
	var decoded struct {
		Amount Amount `json:"amount"`
	}
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("Unmarshal error = %v", err)
	}
	if decoded.Amount != "1000.10" {
		t.Errorf("Amount = %q, want 1000.10", decoded.Amount)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("Marshal error = %v", err)
	}
	if string(encoded) != body {
		t.Errorf("Marshal = %s, want %s", encoded, body)
	}
}
