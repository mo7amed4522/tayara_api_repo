package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newPrincipalTestContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	return c
}

func TestPrincipalTypeConstants(t *testing.T) {
	// The zero value must stay "none" so a missing principal is never mistaken
	// for a real actor type.
	if PrincipalNone != 0 {
		t.Fatalf("PrincipalNone must be the zero value, got %d", PrincipalNone)
	}
	seen := map[PrincipalType]string{}
	for _, tc := range []struct {
		pt   PrincipalType
		name string
	}{
		{PrincipalNone, "none"},
		{PrincipalSystemAdmin, "admin"},
		{PrincipalAgent, "agent"},
		{PrincipalCustomer, "customer"},
		{PrincipalSystem, "system"},
	} {
		if prev, dup := seen[tc.pt]; dup {
			t.Fatalf("principal type %s collides with %s (both %d)", tc.name, prev, tc.pt)
		}
		seen[tc.pt] = tc.name
	}
}

func TestPrincipalIsValid(t *testing.T) {
	tests := []struct {
		name string
		pt   PrincipalType
		want bool
	}{
		{"none", PrincipalNone, false},
		{"system admin", PrincipalSystemAdmin, true},
		{"agent", PrincipalAgent, true},
		{"customer", PrincipalCustomer, true},
		{"system", PrincipalSystem, true},
		{"unknown", PrincipalType(99), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Principal{Type: tt.pt, ID: 1}).IsValid(); got != tt.want {
				t.Fatalf("IsValid() for %s = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestPrincipalIsZero(t *testing.T) {
	tests := []struct {
		name string
		p    Principal
		want bool
	}{
		{"empty struct", Principal{}, true},
		{"explicit none", Principal{Type: PrincipalNone, ID: 5}, true},
		{"admin", Principal{Type: PrincipalSystemAdmin, ID: 7}, false},
		{"agent", Principal{Type: PrincipalAgent, ID: 7}, false},
		{"customer", Principal{Type: PrincipalCustomer, ID: 7}, false},
		{"system", Principal{Type: PrincipalSystem, ID: 7}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.IsZero(); got != tt.want {
				t.Fatalf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrincipalString(t *testing.T) {
	tests := []struct {
		p    Principal
		want string
	}{
		{Principal{Type: PrincipalNone, ID: 0}, "none"},
		{Principal{Type: PrincipalNone, ID: 9}, "none"},
		{Principal{Type: PrincipalSystemAdmin, ID: 7}, "admin:7"},
		{Principal{Type: PrincipalAgent, ID: 42}, "agent:42"},
		{Principal{Type: PrincipalCustomer, ID: 103}, "customer:103"},
		{Principal{Type: PrincipalSystem, ID: 1}, "system:1"},
	}
	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Fatalf("String() = %q, want %q", got, tt.want)
		}
	}
}

func TestSetGetPrincipalRoundTrip(t *testing.T) {
	c := newPrincipalTestContext()
	want := Principal{
		Type:        PrincipalCustomer,
		ID:          103,
		VendorID:    0,
		AuthorityID: 3,
	}
	SetPrincipal(c, want)

	got, ok := GetPrincipal(c)
	if !ok {
		t.Fatal("GetPrincipal() reported no principal after SetPrincipal()")
	}
	if got != want {
		t.Fatalf("GetPrincipal() = %+v, want %+v", got, want)
	}
	if !got.IsValid() {
		t.Fatal("round-tripped principal should be valid")
	}
	if got.String() != "customer:103" {
		t.Fatalf("round-tripped String() = %q", got.String())
	}
}

func TestGetPrincipalEmptyContext(t *testing.T) {
	c := newPrincipalTestContext()

	got, ok := GetPrincipal(c)
	if ok {
		t.Fatal("GetPrincipal() on an empty context reported a principal")
	}
	if !got.IsZero() {
		t.Fatalf("GetPrincipal() on an empty context returned %+v, want the zero principal", got)
	}
	if got != (Principal{}) {
		t.Fatalf("GetPrincipal() = %+v, want Principal{}", got)
	}
}

func TestGetPrincipalNilContext(t *testing.T) {
	if p, ok := GetPrincipal(nil); ok || !p.IsZero() {
		t.Fatalf("GetPrincipal(nil) = (%+v, %v), want (Principal{}, false)", p, ok)
	}
	// Must not panic.
	SetPrincipal(nil, Principal{Type: PrincipalAgent, ID: 1})
}
