// Package signedurl mints and verifies short-lived, tamper-proof tokens for gated document
// downloads. A token binds (document kind, document id, requesting principal, purpose, expiry)
// under an HMAC-SHA256 key that comes from the environment, so a token minted for one document
// or one actor cannot be re-targeted to another.
package signedurl

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
)

// Purpose values carried by a token. They mirror the route family that minted it.
const (
	PurposeCustomerFetch = "customer_fetch"
	PurposeAgentFetch    = "agent_fetch"
	PurposeAdminFetch    = "admin_fetch"
)

// DefaultTTLSeconds is used when storage.signed-url-ttl-seconds is unset or not positive.
const DefaultTTLSeconds = 300

// devKey is a stable, non-secret key so local/dev boots keep working without SIGNED_URL_KEY.
// It is never used outside local/develop: MustLoadKey refuses to start otherwise.
const devKey = "local-dev-only-signed-url-key-0001"

var (
	// ErrExpired is returned when the token is authentic but past its expiry.
	ErrExpired = errors.New("signed url: expired")
	// ErrBadSignature is returned when the token is well-formed but the MAC does not verify.
	ErrBadSignature = errors.New("signed url: bad signature")
	// ErrMalformed is returned when the token cannot be decoded into a payload.
	ErrMalformed = errors.New("signed url: malformed token")
	// ErrKeyMissing is returned when no signing key was loaded.
	ErrKeyMissing = errors.New("signed url: signing key is not configured")
	// ErrNoReplayStore is returned when single-use enforcement is requested but no replay
	// store (Redis) is available outside local/develop.
	ErrNoReplayStore = errors.New("signed url: no replay store available")
)

// Payload is what a token asserts. Every field is covered by the signature.
type Payload struct {
	// Kind is the document table the id belongs to: "booking" or "traveler".
	Kind string
	// DocumentID is the document row id within Kind's table.
	DocumentID uint
	// PrincipalID is the account id that requested the link (customer, agent or admin).
	PrincipalID uint
	// Purpose is one of PurposeCustomerFetch / PurposeAgentFetch / PurposeAdminFetch.
	Purpose string
	// ExpiresAt is the instant after which the token is refused.
	ExpiresAt time.Time
	// TokenID is a random per-token identifier used for single-use enforcement.
	TokenID string
}

var (
	keyMu sync.RWMutex
	key   []byte
)

// SetKey installs the signing key. MustLoadKey calls it at boot; tests call it directly.
func SetKey(k []byte) {
	keyMu.Lock()
	defer keyMu.Unlock()
	key = append([]byte(nil), k...)
}

// MustLoadKey reads SIGNED_URL_KEY and installs it. Outside local/develop an unset or too-short
// key panics so the process never mints links with a placeholder or empty secret.
func MustLoadKey() {
	raw := os.Getenv("SIGNED_URL_KEY")
	if raw == "" {
		if IsDevEnv() {
			raw = devKey
		} else {
			panic("signedurl: SIGNED_URL_KEY is not set; refusing to start (set a key of at least 16 bytes)")
		}
	}
	if len(raw) < 16 {
		panic(fmt.Sprintf("signedurl: SIGNED_URL_KEY is too short (%d bytes); need at least 16", len(raw)))
	}
	SetKey([]byte(raw))
}

// IsDevEnv reports whether the running config is a local/development environment. Only there may
// a built-in key or the in-process replay fallback be used.
func IsDevEnv() bool {
	switch global.GVA_CONFIG.System.Env {
	case "", "local", "develop", "debug", "dev":
		return true
	default:
		return false
	}
}

// TTL is the configured lifetime of a token (default 5 minutes).
func TTL() time.Duration {
	secs := global.GVA_CONFIG.Storage.SignedURLTTLSeconds
	if secs <= 0 {
		secs = DefaultTTLSeconds
	}
	return time.Duration(secs) * time.Second
}

func activeKey() []byte {
	keyMu.RLock()
	defer keyMu.RUnlock()
	return key
}

// Sign mints a token for p, defaulting ExpiresAt to now+TTL and TokenID to a random value.
func Sign(p Payload) (string, time.Time, error) {
	if p.ExpiresAt.IsZero() {
		p.ExpiresAt = time.Now().Add(TTL())
	}
	if p.TokenID == "" {
		p.TokenID = randomTokenID()
	}
	tok, err := signPayload(p)
	return tok, p.ExpiresAt, err
}

// SignWithExpiry mints a token that expires at exactly at (used by tests and by callers that
// need a custom lifetime).
func SignWithExpiry(p Payload, at time.Time) (string, error) {
	p.ExpiresAt = at
	if p.TokenID == "" {
		p.TokenID = randomTokenID()
	}
	return signPayload(p)
}

func signPayload(p Payload) (string, error) {
	k := activeKey()
	if len(k) == 0 {
		return "", ErrKeyMissing
	}
	if p.Kind == "" || p.DocumentID == 0 || p.PrincipalID == 0 || p.Purpose == "" || p.ExpiresAt.IsZero() || p.TokenID == "" {
		return "", ErrMalformed
	}
	body := strings.Join([]string{
		"v1",
		p.Kind,
		strconv.FormatUint(uint64(p.DocumentID), 10),
		strconv.FormatUint(uint64(p.PrincipalID), 10),
		p.Purpose,
		strconv.FormatInt(p.ExpiresAt.Unix(), 10),
		p.TokenID,
	}, "|")
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString([]byte(body)) + "." +
		base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// Verify checks the signature and expiry and returns the asserted payload. The three failure
// modes are distinct for logging, but callers must answer all of them with one generic 401.
func Verify(token string) (Payload, error) {
	if token == "" {
		return Payload{}, ErrMalformed
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Payload{}, ErrMalformed
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Payload{}, ErrMalformed
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Payload{}, ErrMalformed
	}
	k := activeKey()
	if len(k) == 0 {
		return Payload{}, ErrKeyMissing
	}
	mac := hmac.New(sha256.New, k)
	mac.Write(body)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return Payload{}, ErrBadSignature
	}

	fields := strings.Split(string(body), "|")
	if len(fields) != 7 || fields[0] != "v1" {
		return Payload{}, ErrMalformed
	}
	docID, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil {
		return Payload{}, ErrMalformed
	}
	principalID, err := strconv.ParseUint(fields[3], 10, 64)
	if err != nil {
		return Payload{}, ErrMalformed
	}
	expUnix, err := strconv.ParseInt(fields[5], 10, 64)
	if err != nil {
		return Payload{}, ErrMalformed
	}
	p := Payload{
		Kind:        fields[1],
		DocumentID:  uint(docID),
		PrincipalID: uint(principalID),
		Purpose:     fields[4],
		ExpiresAt:   time.Unix(expUnix, 0),
		TokenID:     fields[6],
	}
	if p.Kind == "" || p.DocumentID == 0 || p.PrincipalID == 0 || p.Purpose == "" || p.TokenID == "" {
		return Payload{}, ErrMalformed
	}
	if !time.Now().Before(p.ExpiresAt) {
		return Payload{}, ErrExpired
	}
	return p, nil
}

// Consume enforces single-use for a token id and reports whether this call is the first use.
// It is atomic against Redis (SET NX with the token's TTL). Without Redis it falls back to an
// in-process store in local/develop only and refuses (ErrNoReplayStore) everywhere else, so a
// multi-instance deployment without Redis cannot silently lose the guarantee.
func Consume(tokenID string, ttl time.Duration) (bool, error) {
	if tokenID == "" {
		return false, ErrMalformed
	}
	if ttl <= 0 {
		ttl = TTL()
	}
	if global.GVA_REDIS != nil {
		ok, err := global.GVA_REDIS.SetNX(context.Background(), "signedurl:used:"+tokenID, 1, ttl).Result()
		if err != nil {
			return false, err
		}
		return ok, nil
	}
	if IsDevEnv() {
		return consumeMemory(tokenID, ttl), nil
	}
	return false, ErrNoReplayStore
}

var (
	memMu   sync.Mutex
	memUsed = map[string]time.Time{}
)

func consumeMemory(tokenID string, ttl time.Duration) bool {
	now := time.Now()
	memMu.Lock()
	defer memMu.Unlock()
	for id, exp := range memUsed {
		if now.After(exp) {
			delete(memUsed, id)
		}
	}
	if exp, ok := memUsed[tokenID]; ok && now.Before(exp) {
		return false
	}
	memUsed[tokenID] = now.Add(ttl)
	return true
}

func randomTokenID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// A token without a unique id cannot be single-use; fall back to a nanosecond stamp
		// rather than silently issuing a reusable token.
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(buf)
}
