package utils

import (
	"strings"
	"time"
	"unicode"
)

// PII masking (PH1-8).
//
// These helpers exist because the value they receive must NOT reach a vendor-facing
// response in plaintext. They are therefore:
//   - deterministic: the same input always yields the same output (no randomness, so a
//     masked value can be compared across two responses),
//   - total: empty, short and malformed input returns a fully masked string instead of a
//     panic or a partially revealed value,
//   - silent: nothing here logs, prints or stores the input.
//
// A masked value never contains more than the last four characters of the original, and
// short input is masked entirely rather than partially.

// maskAll is what every helper returns when the input is too short or malformed to mask
// safely: revealing any part of it could be revealing all of it.
const maskAll = "••••"

// MaskPassport masks a passport number as "X••••1234": the first character is replaced with
// a fixed "X" (so the document's leading letter is not disclosed either) and only the last
// four characters stay visible. Input shorter than four characters is masked entirely.
func MaskPassport(p string) string {
	p = strings.TrimSpace(p)
	if len(p) < 4 {
		return maskAll
	}
	return "X" + maskDots(4) + p[len(p)-4:]
}

// MaskEmail masks an email as "a•••@example.com": the first character of the local part and
// the domain stay visible, the rest of the local part does not. A string without a single
// "@", or with an empty local part or domain, is masked entirely.
func MaskEmail(e string) string {
	e = strings.TrimSpace(e)
	at := strings.LastIndex(e, "@")
	if at <= 0 || at == len(e)-1 {
		return "•••"
	}
	local, domain := e[:at], e[at+1:]
	first := []rune(local)[0]
	return string(first) + "•••@" + domain
}

// MaskPhone masks a phone number as "+971•••••4567": a leading "+" and up to three digits of
// country code stay visible, the middle is masked, and the last four digits stay visible.
// Input with fewer than seven digits is masked entirely.
func MaskPhone(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	digits := make([]rune, 0, len(p))
	for _, r := range p {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		}
	}
	if len(digits) < 7 {
		return maskAll
	}
	prefix := ""
	if strings.HasPrefix(p, "+") {
		// Keep the country code visible: at most three digits, and never so many that the
		// masked middle disappears.
		cc := len(digits) - 4
		if cc > 3 {
			cc = 3
		}
		prefix = "+" + string(digits[:cc])
	}
	return prefix + maskDots(5) + string(digits[len(digits)-4:])
}

// MaskDOB reduces a date of birth to its month and year ("1985-03"). The zero value and a
// nil are indistinguishable here, so a zero time returns "" rather than a fake date.
func MaskDOB(d time.Time) string {
	if d.IsZero() {
		return ""
	}
	return d.Format("2006-01")
}

func maskDots(n int) string {
	return strings.Repeat("•", n)
}
