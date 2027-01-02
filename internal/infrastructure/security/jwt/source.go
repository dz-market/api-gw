package jwt

import (
	"context"

	pjwt "github.com/dz-market/platform/security/jwt"
)

type PublicKeySource struct {
	pjwt.PublicKeySource
}

func (s PublicKeySource) Refresh(context.Context) error {
	return nil
}
