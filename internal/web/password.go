package web

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// Accept only the exact profile we issue. Never allocate from untrusted PHC parameters.
const passwordProfile = "$argon2id$v=19$m=65536,t=3,p=1$"

var hashSlots = make(chan struct{}, 2)

func validNewPassword(p string) bool {
	if len(p) > 1024 || !utf8.ValidString(p) {
		return false
	}
	n := utf8.RuneCountInString(p)
	return n >= 15 && n <= 256
}
func derivePassword(p, salt []byte) []byte {
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	return argon2.IDKey(p, salt, 3, 64*1024, 1, 32)
}
func hashPassword(p []byte) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	enc := base64.RawStdEncoding
	return []byte(passwordProfile + enc.EncodeToString(salt) + "$" + enc.EncodeToString(derivePassword(p, salt))), nil
}
func legacyPassword(h []byte) bool {
	return len(h) == 60 && (bytes.HasPrefix(h, []byte("$2a$")) || bytes.HasPrefix(h, []byte("$2b$")) || bytes.HasPrefix(h, []byte("$2y$")))
}
func matchesPassword(h []byte, p string) bool {
	if legacyPassword(h) {
		return len(p) <= 72 && bcrypt.CompareHashAndPassword(h, []byte(p)) == nil
	}
	if len(p) > 1024 || len(h) != len(passwordProfile)+66 || !bytes.HasPrefix(h, []byte(passwordProfile)) {
		return false
	}
	a, b, ok := strings.Cut(string(h[len(passwordProfile):]), "$")
	if !ok || len(a) != 22 || len(b) != 43 {
		return false
	}
	enc := base64.RawStdEncoding.Strict()
	salt, e := enc.DecodeString(a)
	key, err := enc.DecodeString(b)
	return e == nil && err == nil && len(salt) == 16 && len(key) == 32 && subtle.ConstantTimeCompare(key, derivePassword([]byte(p), salt)) == 1
}
