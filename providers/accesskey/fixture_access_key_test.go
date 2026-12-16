package accesskey

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixtureServiceClientAccessKey struct {
	AccessKey string `json:"accessKey"`
	ClientId  string `json:"clientId"`
	KeyId     string `json:"keyId"`
	AccountId string `json:"accountId"`
	Audience  string `json:"audience"`
	PublicJwk struct {
		X string `json:"x"`
	} `json:"publicJwk"`
}

func loadServiceClientFixture(t *testing.T) fixtureServiceClientAccessKey {
	t.Helper()
	raw, err := os.ReadFile("testdata/fixtures.json")
	require.NoError(t, err)

	var fixtures struct {
		ServiceClientAccessKey fixtureServiceClientAccessKey `json:"serviceClientAccessKey"`
	}
	require.NoError(t, json.Unmarshal(raw, &fixtures))
	return fixtures.ServiceClientAccessKey
}

// PKCS8 DER for Ed25519 is a fixed 16 byte prefix followed by the 32 byte seed, so the seed is the LAST 32 bytes.
func seedFromPkcs8AccessKey(t *testing.T, accessKey string) []byte {
	t.Helper()
	segments := strings.SplitN(accessKey, ".", 4)
	require.Len(t, segments, 4)
	der, err := base64.StdEncoding.DecodeString(segments[3])
	require.NoError(t, err)
	require.Len(t, der, 48)
	return der[len(der)-ed25519.SeedSize:]
}

func seedAccessKeyForFixture(t *testing.T, fixture fixtureServiceClientAccessKey) string {
	t.Helper()
	seed := seedFromPkcs8AccessKey(t, fixture.AccessKey)
	return strings.Join([]string{fixture.ClientId, fixture.KeyId, fixture.AccountId, base64.RawURLEncoding.EncodeToString(seed)}, ".")
}

func decodeJwtPart(t *testing.T, part string) map[string]any {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(part)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	return decoded
}

func fixtureProvider(t *testing.T, now time.Time, customDomain ...string) (*accessKeyTokenProvider, fixtureServiceClientAccessKey) {
	t.Helper()
	fixture := loadServiceClientFixture(t)
	provider := NewTokenProvider(seedAccessKeyForFixture(t, fixture), customDomain...).(*accessKeyTokenProvider)
	provider.clock = func() time.Time { return now }
	return provider, fixture
}

var fixtureNow = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func TestFixtureAccessKey_SeedIsLast32BytesOfStandardBase64Pkcs8DerFourthSegment(t *testing.T) {
	fixture := loadServiceClientFixture(t)
	seed := seedFromPkcs8AccessKey(t, fixture.AccessKey)

	jwkX, err := base64.RawURLEncoding.DecodeString(fixture.PublicJwk.X)
	require.NoError(t, err)

	derivedPublicKey := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	assert.Equal(t, ed25519.PublicKey(jwkX), derivedPublicKey)
}

func TestFixtureAccessKey_HeaderHasEdDsaAlgFixtureKidAndAtJwtTyp(t *testing.T) {
	provider, fixture := fixtureProvider(t, fixtureNow)

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	assert.Equal(t, map[string]any{"alg": "EdDSA", "kid": fixture.KeyId, "typ": "at+jwt"}, decodeJwtPart(t, parts[0]))
}

func TestFixtureAccessKey_PayloadClaimsWithDefaultIssuer(t *testing.T) {
	provider, fixture := fixtureProvider(t, fixtureNow)

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	payload := decodeJwtPart(t, strings.Split(token, ".")[1])
	assert.Equal(t, "https://acc_fixture.api.authress.io/v1/clients/sc_fixture", payload["iss"])
	assert.Equal(t, fixture.ClientId, payload["sub"])
	assert.Equal(t, fixture.ClientId, payload["client_id"])
	assert.Equal(t, fixture.Audience, payload["aud"])
	assert.Equal(t, "openid", payload["scope"])
	assert.Equal(t, float64(fixtureNow.Unix()), payload["iat"])
	assert.Equal(t, payload["iat"].(float64)+24*60*60, payload["exp"])
}

func TestFixtureAccessKey_PayloadIssuerMatchesFixtureServiceClientIssuerWithCustomDomain(t *testing.T) {
	provider, _ := fixtureProvider(t, fixtureNow, "auth.example.com")

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	payload := decodeJwtPart(t, strings.Split(token, ".")[1])
	assert.Equal(t, "https://auth.example.com/v1/clients/sc_fixture", payload["iss"])
}

func TestFixtureAccessKey_CustomDomainStripsProtocolAndTrailingSlash(t *testing.T) {
	cases := map[string]string{
		"https scheme":        "https://auth.example.com",
		"http scheme":         "http://auth.example.com",
		"trailing slash":      "auth.example.com/",
		"scheme and trailing": "https://auth.example.com/",
		"empty keeps default": "",
		"bare domain":         "auth.example.com",
	}
	for name, domain := range cases {
		t.Run(name, func(t *testing.T) {
			provider, _ := fixtureProvider(t, fixtureNow, domain)
			token, err := provider.GetToken(context.Background())
			require.NoError(t, err)

			expectedIssuer := "https://auth.example.com/v1/clients/sc_fixture"
			if domain == "" {
				expectedIssuer = "https://acc_fixture.api.authress.io/v1/clients/sc_fixture"
			}
			assert.Equal(t, expectedIssuer, decodeJwtPart(t, strings.Split(token, ".")[1])["iss"])
		})
	}
}

func TestFixtureAccessKey_SignatureVerifiesAgainstFixturePublicJwk(t *testing.T) {
	provider, fixture := fixtureProvider(t, fixtureNow)

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	jwkX, err := base64.RawURLEncoding.DecodeString(fixture.PublicJwk.X)
	require.NoError(t, err)
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)

	assert.True(t, ed25519.Verify(ed25519.PublicKey(jwkX), []byte(parts[0]+"."+parts[1]), signature))
}

func TestFixtureAccessKey_TamperedPayloadFailsSignatureVerification(t *testing.T) {
	provider, fixture := fixtureProvider(t, fixtureNow)

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	parts := strings.Split(token, ".")
	tamperedPayload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"someone_else"}`))
	jwkX, err := base64.RawURLEncoding.DecodeString(fixture.PublicJwk.X)
	require.NoError(t, err)
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)

	assert.False(t, ed25519.Verify(ed25519.PublicKey(jwkX), []byte(parts[0]+"."+tamperedPayload), signature))
}

func TestFixtureAccessKey_TokenIsCachedUntilWithinOneHourOfExpiry(t *testing.T) {
	now := fixtureNow
	provider, _ := fixtureProvider(t, now)
	provider.clock = func() time.Time { return now }

	first, err := provider.GetToken(context.Background())
	require.NoError(t, err)

	now = fixtureNow.Add(23*time.Hour - time.Second)
	stillCached, err := provider.GetToken(context.Background())
	require.NoError(t, err)
	assert.Equal(t, first, stillCached)

	now = fixtureNow.Add(23 * time.Hour)
	regenerated, err := provider.GetToken(context.Background())
	require.NoError(t, err)
	assert.NotEqual(t, first, regenerated)

	regeneratedPayload := decodeJwtPart(t, strings.Split(regenerated, ".")[1])
	assert.Equal(t, float64(now.Unix()), regeneratedPayload["iat"])
}

func TestNewTokenProvider_KeyThatIsNeitherASeedNorPkcs8PanicsWithTheDecodedLength(t *testing.T) {
	cases := map[string]int{
		"31 bytes, one short of a seed":    31,
		"33 bytes, one longer than a seed": 33,
		"zero bytes":                       0,
	}
	for name, keyBytes := range cases {
		t.Run(name, func(t *testing.T) {
			accessKey := "sc_fixture.sc-ed-1.acc_fixture." + base64.RawURLEncoding.EncodeToString(make([]byte, keyBytes))
			assert.PanicsWithValue(t,
				fmt.Sprintf("accesskey.NewTokenProvider: decoded key must be a 32 byte Ed25519 seed or PKCS8 DER, got %d bytes that are not PKCS8: %v", keyBytes, pkcs8ParseError(make([]byte, keyBytes))),
				func() { NewTokenProvider(accessKey) })
		})
	}
}

func pkcs8ParseError(der []byte) error {
	_, err := x509.ParsePKCS8PrivateKey(der)
	return err
}

func TestNewTokenProvider_Pkcs8KeyThatIsNotEd25519Panics(t *testing.T) {
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(ecKey)
	require.NoError(t, err)

	assert.PanicsWithValue(t,
		"accesskey.NewTokenProvider: the PKCS8 private key must be Ed25519, got *ecdsa.PrivateKey",
		func() { NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture." + base64.StdEncoding.EncodeToString(der)) })
}

func TestNewTokenProvider_KeySegmentThatIsNotBase64Panics(t *testing.T) {
	assert.PanicsWithValue(t,
		"accesskey.NewTokenProvider: failed to decode private key: illegal base64 data at input byte 3",
		func() { NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture.not!base64") })
}

func verifiesAgainstFixturePublicJwk(t *testing.T, token string, fixture fixtureServiceClientAccessKey) bool {
	t.Helper()
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	jwkX, err := base64.RawURLEncoding.DecodeString(fixture.PublicJwk.X)
	require.NoError(t, err)
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	require.NoError(t, err)
	return ed25519.Verify(ed25519.PublicKey(jwkX), []byte(parts[0]+"."+parts[1]), signature)
}

func TestNewTokenProvider_FixtureAccessKeyInEveryKeySegmentEncodingSignsATokenTheFixtureJwkVerifies(t *testing.T) {
	fixture := loadServiceClientFixture(t)
	segments := strings.SplitN(fixture.AccessKey, ".", 4)
	require.Contains(t, segments[3], "+", "the fixture key segment must contain a character that differs between the base64 alphabets")
	der, err := base64.StdEncoding.DecodeString(segments[3])
	require.NoError(t, err)

	cases := map[string]string{
		"standard base64 with padding, as the server issues it": base64.StdEncoding.EncodeToString(der),
		"standard base64 without padding":                       base64.RawStdEncoding.EncodeToString(der),
		"base64url with padding":                                base64.URLEncoding.EncodeToString(der),
		"base64url without padding":                             base64.RawURLEncoding.EncodeToString(der),
	}
	for name, keySegment := range cases {
		t.Run(name, func(t *testing.T) {
			provider := NewTokenProvider(strings.Join([]string{segments[0], segments[1], segments[2], keySegment}, ".")).(*accessKeyTokenProvider)
			provider.clock = func() time.Time { return fixtureNow }

			token, err := provider.GetToken(context.Background())
			require.NoError(t, err)
			assert.True(t, verifiesAgainstFixturePublicJwk(t, token, fixture))
		})
	}
}

func TestNewTokenProvider_FewerThanFourSegmentsPanics(t *testing.T) {
	assert.PanicsWithValue(t,
		"accesskey.NewTokenProvider: access key must have format clientId.keyId.accountId.base64PrivateKey",
		func() { NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture") })
}

func TestNewTokenProvider_FixtureAccessKeyExactlyAsIssuedSignsATokenTheFixtureJwkVerifies(t *testing.T) {
	fixture := loadServiceClientFixture(t)
	provider := NewTokenProvider(fixture.AccessKey).(*accessKeyTokenProvider)
	provider.clock = func() time.Time { return fixtureNow }

	token, err := provider.GetToken(context.Background())
	require.NoError(t, err)
	assert.True(t, verifiesAgainstFixturePublicJwk(t, token, fixture))
}

func TestNewTokenProvider_AcceptsPaddedBase64UrlSeedThroughUrlEncodingFallback(t *testing.T) {
	fixture := loadServiceClientFixture(t)
	seed := seedFromPkcs8AccessKey(t, fixture.AccessKey)
	paddedUrlSafe := base64.URLEncoding.EncodeToString(seed)
	require.True(t, strings.HasSuffix(paddedUrlSafe, "="))

	provider := NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture." + paddedUrlSafe)

	assert.NotNil(t, provider)
}
