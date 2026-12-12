package monerium

import (
	"fmt"
	"math/big"
	"strings"
)

// Amount is a money amount as the exact decimal string Monerium sends or
// expects, such as "1000.10". It is never a float, so no precision is lost.
// JSON encodes and decodes it as a plain string with no reformatting: the
// value Monerium sent is the value you read and send back.
type Amount string

// ParseAmount validates s as a decimal amount and returns it unchanged.
// It accepts one or more ASCII digits, optionally followed by "." and one or
// more ASCII digits, for example "0", "1.0" or "1000000.123456789". It rejects
// signs, whitespace, exponents and any other form. Order-specific limits,
// such as at most 2 decimals, are not checked here.
func ParseAmount(s string) (Amount, error) {
	if !isDecimal(s) {
		return "", fmt.Errorf("monerium: invalid amount %q: want digits with an optional fractional part", s)
	}
	return Amount(s), nil
}

// Rat returns the exact value of a as a new *big.Rat, or nil when a is not a
// valid amount as defined by [ParseAmount].
func (a Amount) Rat() *big.Rat {
	if !isDecimal(string(a)) {
		return nil
	}
	r, ok := new(big.Rat).SetString(string(a))
	if !ok {
		return nil
	}
	return r
}

// AmountFromRat formats r as an [Amount] with exactly decimals fractional
// digits. The last digit is rounded to nearest, with halves rounded away from
// zero. A decimals value of 0 or less yields an integer with no ".".
func AmountFromRat(r *big.Rat, decimals int) Amount {
	return Amount(r.FloatString(decimals))
}

// isDecimal reports whether s is one or more ASCII digits, optionally
// followed by "." and one or more ASCII digits.
func isDecimal(s string) bool {
	integer, fraction, hasPoint := strings.Cut(s, ".")
	if !isDigits(integer) {
		return false
	}
	return !hasPoint || isDigits(fraction)
}

// isDigits reports whether s is non-empty and holds only ASCII digits.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
