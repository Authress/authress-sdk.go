package jwt

import (
	"context"
	"fmt"

	authress "github.com/authress/authress-sdk.go"
)

type jwtTokenProvider struct {
	staticToken string
	resolver    func(context.Context) (string, error)
}

// NewTokenProvider creates a TokenProvider that passes through a JWT token.
// Accepts either a static string or a resolver function func(context.Context) (string, error).
// Panics on invalid type.
func NewTokenProvider(tokenOrResolver any) authress.TokenProvider {
	switch v := tokenOrResolver.(type) {
	case string:
		return &jwtTokenProvider{staticToken: v}
	case func(context.Context) (string, error):
		return &jwtTokenProvider{resolver: v}
	default:
		panic(fmt.Sprintf("jwt.NewTokenProvider: unsupported type %T, expected string or func(context.Context) (string, error)", tokenOrResolver))
	}
}

func (p *jwtTokenProvider) GetToken(ctx context.Context) (string, error) {
	if p.resolver != nil {
		return p.resolver(ctx)
	}
	return p.staticToken, nil
}
