package utils

import (
	"strings"
	"time"
	"unicode"
)

const maskAll = "••••"

func MaskPassport(p string) string {
	p = strings.TrimSpace(p)
	if len(p) < 4 {
		return maskAll
	}
	return "X" + maskDots(4) + p[len(p)-4:]
}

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
		cc := len(digits) - 4
		if cc > 3 {
			cc = 3
		}
		prefix = "+" + string(digits[:cc])
	}
	return prefix + maskDots(5) + string(digits[len(digits)-4:])
}
func MaskDOB(d time.Time) string {
	if d.IsZero() {
		return ""
	}
	return d.Format("2006-01")
}

func maskDots(n int) string {
	return strings.Repeat("•", n)
}
