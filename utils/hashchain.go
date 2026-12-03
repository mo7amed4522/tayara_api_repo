package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// HashChainZero is the prev_hash of the first message in a conversation.
const HashChainZero = "0000000000000000000000000000000000000000000000000000000000000000"

func HashChainStep(prev string, parts ...string) string {
	if prev == "" {
		prev = HashChainZero
	}
	h := sha256.New()
	h.Write([]byte(prev))
	for _, p := range parts {
		h.Write([]byte{0})
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyChain(bodies []string, want string) bool {
	prev := HashChainZero
	for _, b := range bodies {
		prev = HashChainStep(prev, b)
	}
	return strings.EqualFold(prev, want)
}
