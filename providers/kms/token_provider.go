package kms

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	authress "github.com/authress/authress-sdk.go"
)

// KmsSettings configures the KMS-based token provider.
type KmsSettings struct {
	ClientId  string // Authress service client ID
	KeyId     string // KMS key ARN or alias
	AccountId string // Authress account ID
	IssuerUrl string // Optional custom domain, defaults to https://{accountId}.api.authress.io
	KmsClient *kms.Client
}

type kmsTokenProvider struct {
	settings  KmsSettings
	issuerUrl string

	mu          sync.Mutex
	cachedToken string
	cachedExp   time.Time
	clock       func() time.Time
}

// NewTokenProvider creates a TokenProvider that signs JWTs using AWS KMS EdDSA keys.
func NewTokenProvider(settings KmsSettings) authress.TokenProvider {
	issuerUrl := settings.IssuerUrl
	if issuerUrl == "" {
		issuerUrl = fmt.Sprintf("https://%s.api.authress.io", settings.AccountId)
	}
	return &kmsTokenProvider{
		settings:  settings,
		issuerUrl: issuerUrl,
		clock:     time.Now,
	}
}

func (p *kmsTokenProvider) GetToken(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.clock()
	if p.cachedToken != "" && now.Add(time.Hour).Before(p.cachedExp) {
		return p.cachedToken, nil
	}

	token, err := p.sign(ctx)
	if err != nil {
		return "", err
	}

	p.cachedToken = token
	p.cachedExp = now.Add(24 * time.Hour)
	return token, nil
}

func (p *kmsTokenProvider) sign(ctx context.Context) (string, error) {
	now := p.clock()

	header := map[string]string{
		"alg": "EdDSA",
		"kid": p.settings.KeyId,
		"typ": "at+jwt",
	}

	payload := map[string]any{
		"aud":       p.settings.AccountId + ".accounts.authress.io",
		"iss":       p.issuerUrl + "/v1/clients/" + p.settings.ClientId,
		"sub":       p.settings.ClientId,
		"client_id": p.settings.ClientId,
		"iat":       now.Unix(),
		"exp":       now.Add(24 * time.Hour).Unix(),
		"scope":     "openid",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("kms: failed to marshal header: %w", err)
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("kms: failed to marshal payload: %w", err)
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerB64 + "." + payloadB64

	signingAlgorithm := types.SigningAlgorithmSpec("EDDSA_ED25519_SHA_512")

	signOutput, err := p.settings.KmsClient.Sign(ctx, &kms.SignInput{
		KeyId:            &p.settings.KeyId,
		Message:          []byte(signingInput),
		MessageType:      types.MessageTypeRaw,
		SigningAlgorithm: signingAlgorithm,
	})
	if err != nil {
		return "", fmt.Errorf("kms: signing failed: %w", err)
	}

	signatureB64 := base64.RawURLEncoding.EncodeToString(signOutput.Signature)
	return signingInput + "." + signatureB64, nil
}
