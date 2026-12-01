package request

import (
	jwt "github.com/golang-jwt/jwt/v4"
)

// Custom claims structure
type CustomClaims struct {
	BaseClaims
	BufferTime int64
	jwt.RegisteredClaims
}

type BaseClaims struct {
	ID          uint
	Username    string
	NickName    string
	AuthorityId uint
	// SessionEpoch is the account's revocation counter at mint time (PH1-9). A guard rejects
	// the token when it no longer matches the account row, so a password reset evicts every
	// session without enumerating tokens.
	SessionEpoch uint
}
