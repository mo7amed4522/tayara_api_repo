package utils

import (
	"strings"
	"testing"
	"time"
)

// TestMaskPassport covers the plan's passport shape plus every degenerate input: nothing
// shorter than four characters may come back with a plaintext character.
func TestMaskPassport(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"full passport", "AB1234567", "X••••4567"},
		{"exactly four", "4567", "X••••4567"},
		{"three chars", "ABC", "••••"},
		{"one char", "A", "••••"},
		{"empty", "", "••••"},
		{"blank", "   ", "••••"},
	}
	for _, tc := range cases {
		if got := MaskPassport(tc.in); got != tc.want {
			t.Fatalf("%s: MaskPassport(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
		if got := MaskPassport(tc.in); got != MaskPassport(tc.in) {
			t.Fatalf("%s: MaskPassport is not deterministic", tc.name)
		}
	}
	if strings.Contains(MaskPassport("ABC"), "ABC") {
		t.Fatalf("a short passport must be masked entirely, got %q", MaskPassport("ABC"))
	}
}

func TestMaskEmail(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"normal", "alice@example.com", "a•••@example.com"},
		{"single char local", "a@b.co", "a•••@b.co"},
		{"no at sign", "alice.example.com", "•••"},
		{"empty", "", "•••"},
		{"at at start", "@example.com", "•••"},
		{"at at end", "alice@", "•••"},
	}
	for _, tc := range cases {
		if got := MaskEmail(tc.in); got != tc.want {
			t.Fatalf("%s: MaskEmail(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestMaskPhone(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"uae number", "+971501234567", "+971•••••4567"},
		{"no country code", "0501234567", "•••••4567"},
		{"too short", "1", "••••"},
		{"six digits", "123456", "••••"},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		if got := MaskPhone(tc.in); got != tc.want {
			t.Fatalf("%s: MaskPhone(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
	if got := MaskPhone("+971501234567"); !strings.HasSuffix(got, "4567") {
		t.Fatalf("phone mask must keep the last four digits, got %q", got)
	}
}

func TestMaskDOB(t *testing.T) {
	dob := time.Date(1985, 3, 15, 0, 0, 0, 0, time.UTC)
	if got := MaskDOB(dob); got != "1985-03" {
		t.Fatalf("MaskDOB = %q, want 1985-03", got)
	}
	if got := MaskDOB(time.Time{}); got != "" {
		t.Fatalf("zero DOB must be empty, got %q", got)
	}
	if MaskDOB(dob) != MaskDOB(dob) {
		t.Fatal("MaskDOB is not deterministic")
	}
}
