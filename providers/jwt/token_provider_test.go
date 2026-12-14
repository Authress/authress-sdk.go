package jwt

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetToken_StaticStringIsReturnedUnchangedWithoutAnyValidation(t *testing.T) {
	cases := map[string]string{
		"well formed looking jwt":  "aaa.bbb.ccc",
		"empty string":             "",
		"not a jwt at all":         "not-a-token",
		"surrounding whitespace":   "  aaa.bbb.ccc  ",
		"unsigned alg none shaped": "eyJhbGciOiJub25lIn0.e30.",
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := NewTokenProvider(token).GetToken(context.Background())
			require.NoError(t, err)
			assert.Equal(t, token, result)
		})
	}
}

func TestGetToken_ResolverResultAndErrorArePassedThrough(t *testing.T) {
	resolverFailure := errors.New("resolver failed")
	cases := map[string]struct {
		resolver      func(context.Context) (string, error)
		expectedToken string
		expectedErr   error
	}{
		"token":               {func(context.Context) (string, error) { return "aaa.bbb.ccc", nil }, "aaa.bbb.ccc", nil},
		"error with token":    {func(context.Context) (string, error) { return "partial", resolverFailure }, "partial", resolverFailure},
		"error without token": {func(context.Context) (string, error) { return "", resolverFailure }, "", resolverFailure},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			result, err := NewTokenProvider(c.resolver).GetToken(context.Background())
			assert.Equal(t, c.expectedToken, result)
			assert.Equal(t, c.expectedErr, err)
		})
	}
}

func TestGetToken_ResolverIsCalledOnEveryCallWithTheCallersContext(t *testing.T) {
	type contextKey struct{}
	calls := 0
	var seen any
	provider := NewTokenProvider(func(ctx context.Context) (string, error) {
		calls++
		seen = ctx.Value(contextKey{})
		return "aaa.bbb.ccc", nil
	})

	ctx := context.WithValue(context.Background(), contextKey{}, "caller")
	_, _ = provider.GetToken(ctx)
	_, _ = provider.GetToken(ctx)

	assert.Equal(t, 2, calls)
	assert.Equal(t, "caller", seen)
}

func TestNewTokenProvider_UnsupportedTypesPanicWithTypeInMessage(t *testing.T) {
	cases := map[string]struct {
		input   any
		message string
	}{
		"nil":                      {nil, "jwt.NewTokenProvider: unsupported type <nil>, expected string or func(context.Context) (string, error)"},
		"integer":                  {42, "jwt.NewTokenProvider: unsupported type int, expected string or func(context.Context) (string, error)"},
		"byte slice":               {[]byte("aaa.bbb.ccc"), "jwt.NewTokenProvider: unsupported type []uint8, expected string or func(context.Context) (string, error)"},
		"resolver without context": {func() (string, error) { return "", nil }, "jwt.NewTokenProvider: unsupported type func() (string, error), expected string or func(context.Context) (string, error)"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.PanicsWithValue(t, c.message, func() { NewTokenProvider(c.input) })
		})
	}
}
