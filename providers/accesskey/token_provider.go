package accesskey

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	authress "github.com/authress/authress-sdk.go"
)

type accessKeyTokenProvider struct {
	clientId   string
	keyId      string
	accountId  string
	privateKey ed25519.PrivateKey
	issuerUrl  string

	mu          sync.Mutex
	cachedToken string
	cachedExp   time.Time
	clock       func() time.Time
}

// NewTokenProvider creates a TokenProvider that signs JWTs using an Authress access key.
// The access key format is: clientId.keyId.accountId.base64PrivateKey
// If authressCustomDomain is provided, it overrides the default API URL for the JWT issuer claim.
func NewTokenProvider(accessKey string, authressCustomDomain ...string) authress.TokenProvider {
	parts := strings.SplitN(accessKey, ".", 4)
	if len(parts) != 4 {
		panic("accesskey.NewTokenProvider: access key must have format clientId.keyId.accountId.base64PrivateKey")
	}

	clientId := parts[0]
	keyId := parts[1]
	accountId := parts[2]
	keyData := parts[3]

	// Authress issues the key segment as standard base64, newer keys use base64url, so both alphabets are normalized to base64url before decoding.
	normalizedKeyData := strings.TrimRight(strings.NewReplacer("+", "-", "/", "_").Replace(keyData), "=")
	decodedKey, err := base64.RawURLEncoding.DecodeString(normalizedKeyData)
	if err != nil {
		panic(fmt.Sprintf("accesskey.NewTokenProvider: failed to decode private key: %v", err))
	}

	privateKey := privateKeyFromDecodedKey(decodedKey)

	issuerUrl := fmt.Sprintf("https://%s.api.authress.io", accountId)
	if len(authressCustomDomain) > 0 && authressCustomDomain[0] != "" {
		domain := authressCustomDomain[0]
		// Strip protocol if provided
		domain = strings.TrimPrefix(domain, "https://")
		domain = strings.TrimPrefix(domain, "http://")
		// Strip trailing slash
		domain = strings.TrimRight(domain, "/")
		issuerUrl = "https://" + domain
	}

	return &accessKeyTokenProvider{
		clientId:   clientId,
		keyId:      keyId,
		accountId:  accountId,
		privateKey: privateKey,
		issuerUrl:  issuerUrl,
		clock:      time.Now,
	}
}

// privateKeyFromDecodedKey accepts the PKCS8 DER that the Authress API issues in every access key, and the bare 32 byte Ed25519 seed that earlier versions of this provider required.
func privateKeyFromDecodedKey(decodedKey []byte) ed25519.PrivateKey {
	if len(decodedKey) == ed25519.SeedSize {
		return ed25519.NewKeyFromSeed(decodedKey)
	}
	parsedKey, err := x509.ParsePKCS8PrivateKey(decodedKey)
	if err != nil {
		panic(fmt.Sprintf("accesskey.NewTokenProvider: decoded key must be a %d byte Ed25519 seed or PKCS8 DER, got %d bytes that are not PKCS8: %v", ed25519.SeedSize, len(decodedKey), err))
	}
	ed25519Key, isEd25519 := parsedKey.(ed25519.PrivateKey)
	if !isEd25519 {
		panic(fmt.Sprintf("accesskey.NewTokenProvider: the PKCS8 private key must be Ed25519, got %T", parsedKey))
	}
	return ed25519Key
}

func (p *accessKeyTokenProvider) GetToken(_ context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.clock()
	// Regenerate if cached token is within 1 hour of expiry
	if p.cachedToken != "" && now.Add(time.Hour).Before(p.cachedExp) {
		return p.cachedToken, nil
	}

	token, err := p.sign()
	if err != nil {
		return "", err
	}

	p.cachedToken = token
	p.cachedExp = now.Add(24 * time.Hour)
	return token, nil
}

func (p *accessKeyTokenProvider) sign() (string, error) {
	now := p.clock()

	header := map[string]string{
		"alg": "EdDSA",
		"kid": p.keyId,
		"typ": "at+jwt",
	}

	payload := map[string]any{
		"aud":       p.accountId + ".accounts.authress.io",
		"iss":       p.issuerUrl + "/v1/clients/" + p.clientId,
		"sub":       p.clientId,
		"client_id": p.clientId,
		"iat":       now.Unix(),
		"exp":       now.Add(24 * time.Hour).Unix(),
		"scope":     "openid",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("accesskey: failed to marshal header: %w", err)
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("accesskey: failed to marshal payload: %w", err)
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)

	signingInput := headerB64 + "." + payloadB64
	signature := ed25519.Sign(p.privateKey, []byte(signingInput))
	signatureB64 := base64.RawURLEncoding.EncodeToString(signature)

	return signingInput + "." + signatureB64, nil
}
