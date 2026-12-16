package jwt

import (
	"crypto/rsa"
	"fmt"

	jwtgo "github.com/golang-jwt/jwt/v5"
)

const minKeyBits = 2048

func ParsePublicKey(publicPEM string) (*rsa.PublicKey, error) {
	key, err := jwtgo.ParseRSAPublicKeyFromPEM([]byte(publicPEM))
	if err != nil {
		return nil, fmt.Errorf("parse RSA public key: %w", err)
	}

	if bits := key.N.BitLen(); bits < minKeyBits {
		return nil, fmt.Errorf("RSA public key is %d bits, minimum is %d", bits, minKeyBits)
	}

	return key, nil
}
