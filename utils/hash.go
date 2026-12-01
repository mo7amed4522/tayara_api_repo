package utils

import (
	"crypto/md5"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// BcryptHash uses bcrypt to encrypt passwords.
func BcryptHash(password string) string {
	bytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes)
}

// BcryptCheck Compare plaintext password and database hash value
func BcryptCheck(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// DummyPasswordHash is a valid bcrypt hash of "dummy-password-for-timing-equalization",
// generated once with BcryptHash at the package's cost factor (bcrypt.DefaultCost = 10, hence
// the $2a$10$ prefix). Login paths compare the submitted password against it when no account
// matches, so an unknown account costs the same wall-clock time as a known account with a
// wrong password — otherwise response time is an account-enumeration oracle.
//
// It is a hardcoded literal on purpose: regenerating it per request, or generating it at a
// lower cost, would change the time a miss takes and reopen the oracle. A test asserts its
// cost still equals the cost BcryptHash produces today.
var DummyPasswordHash = "$2a$10$gWMRzG16UuB3.yrL1JkmmuuBFpIt6MhBm4kFC3IOuCGfWmC5MaOv6"

// lastDummyMatch keeps the (always false) result of BurnPasswordCheck reachable so the
// comparison cannot be eliminated as dead work.
var lastDummyMatch bool

// BurnPasswordCheck spends one real bcrypt comparison on a path that has no stored hash to
// compare against. Callers ignore the answer; the point is the time it takes.
func BurnPasswordCheck(password string) {
	lastDummyMatch = BcryptCheck(password, DummyPasswordHash)
	_ = lastDummyMatch
}

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: MD5V
//@description: md5 encryption
//@param: str []byte
//@return: string

func MD5V(str []byte, b ...byte) string {
	h := md5.New()
	h.Write(str)
	return hex.EncodeToString(h.Sum(b))
}
