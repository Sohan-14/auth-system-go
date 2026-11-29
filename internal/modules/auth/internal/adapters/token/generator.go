package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// Generator creates 256-bit random tokens. A fast SHA-256 is enough to store
// them, because the tokens have full entropy (unlike passwords).
type Generator struct{}

// NewGenerator build the Generator
func NewGenerator() *Generator { return &Generator{} }

// New returns a URL-safe token (sent to the client once) and its hash (stored).
func (g *Generator) New() (string, string) {
	var b [32]byte
	_, _ = rand.Read(b[:]) // never fails on Go 1.24+
	tok := base64.RawURLEncoding.EncodeToString(b[:])
	return tok, g.Hash(tok)
}

// Hash returns the lowercase hex-encoded SHA-256 of token.
func (*Generator) Hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
