package core

import (
	"os"
	"strings"
)

func expandEnv(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	i := 0
	n := len(raw)
	for i < n {
		c := raw[i]
		if c != '$' || i+1 >= n || (raw[i+1] != '{') {
			b.WriteByte(c)
			i++
			continue
		}
		end := strings.IndexByte(raw[i+2:], '}')
		if end < 0 {
			b.WriteString(raw[i:])
			break
		}
		end += i + 2
		expr := raw[i+2 : end]
		i = end + 1
		b.WriteString(evalEnvExpr(expr))
	}
	return b.String()
}

func evalEnvExpr(expr string) string {
	name := expr
	hasDefault := false
	preserveEmpty := false
	if j := strings.Index(expr, ":-"); j >= 0 {
		name = expr[:j]
		hasDefault = true
	} else if j := strings.Index(expr, "-"); j >= 0 {
		name = expr[:j]
		hasDefault = true
		preserveEmpty = true
	}
	val, ok := os.LookupEnv(name)
	if ok && val != "" {
		return val
	}
	if ok && preserveEmpty {
		return val
	}
	if hasDefault {
		d := expr[len(name):]
		d = strings.TrimPrefix(d, ":")
		d = strings.TrimPrefix(d, "-")
		return d
	}
	return ""
}
