package share

import (
	"crypto/rand"
	"encoding/base64"
)

type TokenGenerator struct{}

func (TokenGenerator) NewToken(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
