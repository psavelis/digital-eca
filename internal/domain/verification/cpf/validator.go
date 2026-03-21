// Package cpf provides pure-Go validation of Brazilian CPF numbers using the
// official mod-11 check-digit algorithm. No network calls; safe for concurrent use.
package cpf

import (
	"regexp"
	"strings"
)

var nonDigit = regexp.MustCompile(`\D`)

// Validator implements the domain CPFValidator port.
type Validator struct{}

// New returns a zero-allocation CPF Validator.
func New() *Validator { return &Validator{} }

// Validate returns true when cpf has exactly 11 digits that pass both
// check-digit validations. Formatting characters (dots, hyphens) are stripped.
// All-same-digit sequences are rejected (e.g. "00000000000").
func (v *Validator) Validate(cpf string) bool {
	digits := nonDigit.ReplaceAllString(strings.TrimSpace(cpf), "")
	if len(digits) != 11 {
		return false
	}
	if allSame(digits) {
		return false
	}
	return checkDigit(digits, 9) && checkDigit(digits, 10)
}

func checkDigit(digits string, pos int) bool {
	sum := 0
	weight := pos + 1
	for i := 0; i < pos; i++ {
		sum += int(digits[i]-'0') * weight
		weight--
	}
	remainder := (sum * 10) % 11
	if remainder == 10 || remainder == 11 {
		remainder = 0
	}
	return remainder == int(digits[pos]-'0')
}

func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}
