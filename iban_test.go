package monerium

import (
	"encoding/json"
	"testing"
	"unicode/utf8"
)

func TestNormalizeIBAN(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  IBAN
	}{
		{"spaced lowercase", "ee12 7310 1381 5551 2606 6826 02", "EE127310138155512606682602"},
		{"tabs, newlines and no-break spaces", "EE12\t7310\n1381\r\n5551 2606 6826 02", "EE127310138155512606682602"},
		{"already normalized", "GB82WEST12345698765432", "GB82WEST12345698765432"},
		{"empty", "", ""},
		{"wrong check digits", "gb83 west 1234 5698 7654 32", "GB83WEST12345698765432"},
	}
	for _, tt := range tests {
		if got := NormalizeIBAN(tt.input); got != tt.want {
			t.Errorf("%s: NormalizeIBAN(%q) = %q, want %q", tt.name, tt.input, got, tt.want)
		}
	}
}

func TestIBANShort(t *testing.T) {
	tests := []struct {
		name string
		iban IBAN
		want string
	}{
		{"normalized", "EE127310138155512606682602", "EE12...2602"},
		{"spaced lowercase", "ee12 7310 1381 5551 2606 6826 02", "EE12...2602"},
		{"11 characters", "ee12 3456 789", "EE123456789"},
		{"shorter than 11", "ab 12", "AB12"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		if got := tt.iban.Short(); got != tt.want {
			t.Errorf("%s: IBAN(%q).Short() = %q, want %q", tt.name, tt.iban, got, tt.want)
		}
	}
}

func TestIBANShortNonASCII(t *testing.T) {
	iban := IBAN("ÉÉ12ÅÅÅÅÅÅÅÅÖÖ")
	got := iban.Short()
	if !utf8.ValidString(got) {
		t.Errorf("IBAN(%q).Short() = %q, want valid UTF-8", iban, got)
	}
	if want := "ÉÉ12...ÅÅÖÖ"; got != want {
		t.Errorf("IBAN(%q).Short() = %q, want %q", iban, got, want)
	}
}

func TestIBANValid(t *testing.T) {
	valid := []IBAN{
		"GB82WEST12345698765432",
		"DE89370400440532013000",
		"NO9386011117947",
		"GB16WEST12345698765432123456789012", // 34 characters, the maximum
	}
	for _, iban := range valid {
		if !iban.Valid() {
			t.Errorf("IBAN(%q).Valid() = false, want true", iban)
		}
	}
	invalid := []struct {
		name string
		iban IBAN
	}{
		{"Monerium doc example, bad checksum", "EE127310138155512606682602"},
		{"wrong check digits", "GB83WEST12345698765432"},
		{"lowercase", "gb82west12345698765432"},
		{"spaced", "GB82 WEST 1234 5698 7654 32"},
		{"empty", ""},
		{"country code and check digits only", "GB82"},
		{"digit in country code", "1B82WEST12345698765432"},
		{"letter in check digits", "GB8AWEST12345698765432"},
		{"punctuation in BBAN", "GB82WEST-12345698765432"},
		{"35 characters with a valid checksum", "GB14WEST123456987654321234567890123"},
		{"non-ASCII letter", "GB82WÉST12345698765432"},
	}
	for _, tt := range invalid {
		if tt.iban.Valid() {
			t.Errorf("%s: IBAN(%q).Valid() = true, want false", tt.name, tt.iban)
		}
	}
}

func TestIBANJSONRoundTrip(t *testing.T) {
	const body = `{"iban":"ee12 7310 1381 5551 2606 6826 02"}`
	var decoded struct {
		IBAN IBAN `json:"iban"`
	}
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("Unmarshal error = %v", err)
	}
	if decoded.IBAN != "ee12 7310 1381 5551 2606 6826 02" {
		t.Errorf("IBAN = %q, want the value unchanged", decoded.IBAN)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("Marshal error = %v", err)
	}
	if string(encoded) != body {
		t.Errorf("Marshal = %s, want %s", encoded, body)
	}
}
