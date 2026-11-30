// Package seedkit holds the small helpers every demo seed initializer shares: stable, publicly
// reachable image/document URLs (no fake hostnames), deterministic slugs so the same entity always
// gets the same picture, and pointer/time conveniences.
//
// Images are served by Lorem Picsum (real photographs, one per seed) and documents by a public
// sample PDF, so every seeded URL resolves to an actual file.
package seedkit

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"
)

// SamplePDF is a small, public, always-available PDF used for seeded document rows.
const SamplePDF = "https://pdfobject.com/pdf/sample.pdf"

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns a human label into a URL-safe, stable key ("Paris & Amsterdam" -> "paris-amsterdam").
func Slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// Image returns a real, stable landscape photo (1200x800) for the given key.
func Image(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/1200/800", Slug(key))
}

// Wide returns a real 1600x900 photo, for pack/cover backgrounds.
func Wide(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/1600/900", Slug(key))
}

// Banner returns a real 1600x600 photo, for ad creatives (banner aspect ratio).
func Banner(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/1600/600", Slug(key))
}

// Thumb returns a real 640x420 photo, for cards and list rows.
func Thumb(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/640/420", Slug(key))
}

// Avatar returns a real 400x400 photo, for profile images.
func Avatar(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/400/400", Slug(key))
}

// Square returns a real 600x600 photo, for icons/tiles.
func Square(key string) string {
	return fmt.Sprintf("https://picsum.photos/seed/tayara-%s/600/600", Slug(key))
}

// Document returns a real, downloadable PDF for the given document key.
func Document(_ string) string { return SamplePDF }

// Rand returns a deterministic pseudo-random source so seed runs are reproducible.
func Rand(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// Pick returns a deterministic element of list.
func Pick(list []string, i int) string {
	if len(list) == 0 {
		return ""
	}
	if i < 0 {
		i = -i
	}
	return list[i%len(list)]
}

// UintPtr / IntPtr / StrPtr / TimePtr are small pointer constructors for optional columns.
func UintPtr(v uint) *uint    { return &v }
func IntPtr(v int) *int       { return &v }
func StrPtr(s string) *string { return &s }
func TimePtr(t time.Time) *time.Time {
	return &t
}

// Hours returns now shifted by h hours (negative = past) as a pointer.
func Hours(now time.Time, h int) *time.Time {
	t := now.Add(time.Duration(h) * time.Hour)
	return &t
}

// Days returns now shifted by d days (negative = past) as a pointer.
func Days(now time.Time, d int) *time.Time {
	t := now.AddDate(0, 0, d)
	return &t
}

// MoneyPercentOf returns bps basis points of amount, mirroring utils.MoneyPercentOf for seeds
// (money is int64 minor units, percent is int64 basis points).
func MoneyPercentOf(amount, bps int64) int64 {
	if amount <= 0 || bps <= 0 {
		return 0
	}
	return amount * bps / 10000
}
