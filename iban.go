package monerium

import (
	"strings"
	"unicode"
)

const (
	// maxIBANLength is the longest IBAN ISO 13616 allows.
	maxIBANLength = 34
	// shortIBANLength is the length of the short form, such as "EE12...2602".
	shortIBANLength = 11
)

// IBAN is an International Bank Account Number, such as
// "EE127310138155512606682602". JSON encodes and decodes it as a plain string
// with no normalization or validation: the value Monerium sent is the value
// you read. Use [NormalizeIBAN] on user input before sending it to the API.
type IBAN string

// NormalizeIBAN returns s with every whitespace character removed (anything
// [unicode.IsSpace] reports, such as spaces, tabs, newlines and no-break
// spaces) and the rest uppercased. It does not validate: invalid input comes
// back normalized, not rejected. Use [IBAN.Valid] to check the result.
func NormalizeIBAN(s string) IBAN {
	return IBAN(strings.ToUpper(strings.Map(dropSpace, s)))
}

// Short returns the short form of i used in Monerium's redeem-order signature
// messages: the first 4 characters, "...", then the last 4, always 11
// characters, such as "EE12...2602". It normalizes i first, as
// [NormalizeIBAN] does, so spaced or lowercase input shortens correctly. A
// normalized value of 11 characters or fewer is returned unchanged. Short
// counts characters as runes and does not validate the check digits.
func (i IBAN) Short() string {
	runes := []rune(string(NormalizeIBAN(string(i))))
	if len(runes) <= shortIBANLength {
		return string(runes)
	}
	return string(runes[:4]) + "..." + string(runes[len(runes)-4:])
}

// Valid reports whether i is a well-formed IBAN that can be sent to the API
// as-is. It requires i to be in normalized form (equal to [NormalizeIBAN] of
// itself), so lowercase or spaced input is invalid; validate user input with
// NormalizeIBAN(s).Valid(). It checks that i is at most 34 characters, made of
// 2 letters A-Z, 2 digits, then 1 to 30 letters A-Z or digits, and that the
// ISO 13616 mod-97 check gives remainder 1. It does not check country-specific
// lengths.
func (i IBAN) Valid() bool {
	s := string(i)
	return s == string(NormalizeIBAN(s)) && hasIBANStructure(s) && ibanMod97(s) == 1
}

// dropSpace is a [strings.Map] mapping that drops whitespace runes.
func dropSpace(r rune) rune {
	if unicode.IsSpace(r) {
		return -1
	}
	return r
}

// hasIBANStructure reports whether s is 2 ASCII letters A-Z, 2 ASCII digits
// and 1 or more ASCII letters A-Z or digits, at most 34 characters in total.
func hasIBANStructure(s string) bool {
	if len(s) < 5 || len(s) > maxIBANLength {
		return false
	}
	return isUpperLetters(s[:2]) && isDigits(s[2:4]) && isUpperAlphanumeric(s[4:])
}

// ibanMod97 returns the ISO 13616 mod-97 remainder of s, which must pass
// hasIBANStructure. It moves the first 4 characters to the end, reads each
// letter as its two-digit number (A=10 ... Z=35), and reduces the number
// digit by digit so it never overflows.
func ibanMod97(s string) int {
	rearranged := s[4:] + s[:4]
	remainder := 0
	for i := 0; i < len(rearranged); i++ {
		c := rearranged[i]
		if isUpperLetter(c) {
			remainder = (remainder*100 + int(c-'A') + 10) % 97
			continue
		}
		remainder = (remainder*10 + int(c-'0')) % 97
	}
	return remainder
}

// isUpperLetters reports whether s holds only ASCII letters A-Z.
func isUpperLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isUpperLetter(s[i]) {
			return false
		}
	}
	return true
}

// isUpperAlphanumeric reports whether s holds only ASCII letters A-Z and
// ASCII digits.
func isUpperAlphanumeric(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isUpperLetter(s[i]) && (s[i] < '0' || s[i] > '9') {
			return false
		}
	}
	return true
}

// isUpperLetter reports whether c is an ASCII letter A-Z.
func isUpperLetter(c byte) bool {
	return c >= 'A' && c <= 'Z'
}
