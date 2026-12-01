package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// CodeGenerator creates 6-digit numeric codes.
type CodeGenerator struct{}

// NewCodeGenerator build the CodeGenerator
func NewCodeGenerator() *CodeGenerator {
	return &CodeGenerator{}
}

// New returns a uniformly random code and the hash to store.
func (g *CodeGenerator) New() (string, string) {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	code := fmt.Sprintf("%06d", n.Int64())
	return code, hashCode(code)
}

// Matches compares code with a stored hash in constant time.
func (*CodeGenerator) Matches(code string, hash string) bool {
	return hashCode(code) == hash
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}
