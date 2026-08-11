package accesskey

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fixedKey() (string, ed25519.PublicKey) {
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}
	encodedSeed := base64.RawURLEncoding.EncodeToString(seed)
	accessKey := "test-client.test-key.test-account." + encodedSeed

	pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	return accessKey, pub
}

func TestGetToken_ExactJWTOutput(t *testing.T) {
	accessKey, pubKey := fixedKey()
	fixedTime := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

	provider := NewTokenProvider(accessKey).(*accessKeyTokenProvider)
	provider.clock = func() time.Time { return fixedTime }

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	parts := strings.Split(token, ".")
	require.Len(t, parts, 3, "JWT must have 3 parts")

	// Decode and verify header
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	require.NoError(t, err)

	var header map[string]string
	require.NoError(t, json.Unmarshal(headerJSON, &header))
	assert.Equal(t, "EdDSA", header["alg"])
	assert.Equal(t, "test-key", header["kid"])
	assert.Equal(t, "at+jwt", header["typ"])

	// Decode and verify payload
	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal(payloadJSON, &payload))
	assert.Equal(t, "test-account.accounts.authress.io", payload["aud"])
	assert.Equal(t, "https://test-account.api.authress.io/v1/clients/test-client", payload["iss"])
	assert.Equal(t, "test-client", payload["sub"])
	assert.Equal(t, "test-client", payload["client_id"])
	assert.Equal(t, "openid", payload["scope"])
	assert.Equal(t, float64(fixedTime.Unix()), payload["iat"])
	assert.Equal(t, float64(fixedTime.Add(24*time.Hour).Unix()), payload["exp"])

	// Verify signature
	signingInput := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)
	assert.True(t, ed25519.Verify(pubKey, []byte(signingInput), sig), "signature must be valid")
}

func TestGetToken_CachingBehavior(t *testing.T) {
	accessKey, _ := fixedKey()
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

	provider := NewTokenProvider(accessKey).(*accessKeyTokenProvider)
	provider.clock = func() time.Time { return now }

	// First call at T
	tokenA, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	// Advance 1 minute — still well within 23h cache window
	now = now.Add(1 * time.Minute)
	tokenB, err := provider.GetToken(context.Background())
	require.NoError(t, err)
	assert.Equal(t, tokenA, tokenB, "token must be cached within the 23h window")

	// Advance to T + 23h + 1s — within 1 hour of the 24h expiry, forces re-sign
	now = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC).Add(23*time.Hour + 1*time.Second)
	tokenC, err := provider.GetToken(context.Background())
	require.NoError(t, err)
	assert.NotEqual(t, tokenA, tokenC, "token must be regenerated when within 1h of expiry")
}
