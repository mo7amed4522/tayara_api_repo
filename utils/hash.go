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

func BcryptCheck(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

var DummyPasswordHash = "$2a$10$gWMRzG16UuB3.yrL1JkmmuuBFpIt6MhBm4kFC3IOuCGfWmC5MaOv6"
var lastDummyMatch bool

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
