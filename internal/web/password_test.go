package web

import (
	"crypto/rand"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"testing"
)

func TestPassword311(t *testing.T) {
	for _, n := range []int{14, 15, 256, 257} {
		if validNewPassword(strings.Repeat("🐦", n)) != (n >= 15 && n <= 256) {
			t.Fatal(n)
		}
	}
	p := strings.Repeat(rand.Text(), 4)
	a, e := hashPassword([]byte(p))
	b, err := hashPassword([]byte(p))
	if e != nil || err != nil || string(a) == string(b) || !matchesPassword(a, p) || matchesPassword(a, p+"x") {
		t.Fatal("Argon2id verification or salt")
	}
	for _, bad := range []string{"", string(a[:50]), strings.Replace(string(a), "65536", "99999", 1), string(a) + "="} {
		if matchesPassword([]byte(bad), p) {
			t.Fatal("invalid PHC accepted")
		}
	}
	old := p[:72]
	h, err := bcrypt.GenerateFromPassword([]byte(old), bcrypt.MinCost)
	if err != nil || !matchesPassword(h, old) || matchesPassword(h, p) {
		t.Fatal("legacy length")
	}
}
