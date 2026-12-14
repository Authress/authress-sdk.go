package accesskey

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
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

func TestNewTokenProvider_WrongSeedLengthPanicsWithDecodedLengthMessage(t *testing.T) {
	cases := map[string]struct {
		seedBytes int
		message   string
	}{
		"31 bytes, one short": {31, "accesskey.NewTokenProvider: decoded key must be 32 bytes, got 31"},
		"33 bytes, one long":  {33, "accesskey.NewTokenProvider: decoded key must be 32 bytes, got 33"},
		"zero bytes":          {0, "accesskey.NewTokenProvider: decoded key must be 32 bytes, got 0"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			accessKey := "sc_fixture.sc-ed-1.acc_fixture." + base64.RawURLEncoding.EncodeToString(make([]byte, c.seedBytes))
			assert.PanicsWithValue(t, c.message, func() { NewTokenProvider(accessKey) })
		})
	}
}

func TestNewTokenProvider_FewerThanFourSegmentsPanics(t *testing.T) {
	assert.PanicsWithValue(t,
		"accesskey.NewTokenProvider: access key must have format clientId.keyId.accountId.base64PrivateKey",
		func() { NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture") })
}

func TestWillChangeInPhase1_NewTokenProviderPanicsOnTheFixturePkcs8AccessKeyBecauseStandardBase64IsNotBase64Url(t *testing.T) {
	fixture := loadServiceClientFixture(t)

	assert.PanicsWithValue(t,
		"accesskey.NewTokenProvider: failed to decode private key: illegal base64 data at input byte 51",
		func() { NewTokenProvider(fixture.AccessKey) })
}

func TestNewTokenProvider_AcceptsPaddedBase64UrlSeedThroughUrlEncodingFallback(t *testing.T) {
	fixture := loadServiceClientFixture(t)
	seed := seedFromPkcs8AccessKey(t, fixture.AccessKey)
	paddedUrlSafe := base64.URLEncoding.EncodeToString(seed)
	require.True(t, strings.HasSuffix(paddedUrlSafe, "="))

	provider := NewTokenProvider("sc_fixture.sc-ed-1.acc_fixture." + paddedUrlSafe)

	assert.NotNil(t, provider)
}
