package accesskey

import (
	"context"
	"crypto/ed25519"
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

	seed, err := base64.RawURLEncoding.DecodeString(keyData)
	if err != nil {
		seed, err = base64.URLEncoding.DecodeString(keyData)
		if err != nil {
			panic(fmt.Sprintf("accesskey.NewTokenProvider: failed to decode private key: %v", err))
		}
	}

	if len(seed) != ed25519.SeedSize {
		panic(fmt.Sprintf("accesskey.NewTokenProvider: decoded key must be %d bytes, got %d", ed25519.SeedSize, len(seed)))
	}

	privateKey := ed25519.NewKeyFromSeed(seed)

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
