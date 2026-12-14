package kms

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
)

var fixedNow = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

var stubSignature = []byte("stub-signature-bytes-from-kms")

type kmsSignRequestBody struct {
	KeyId            string `json:"KeyId"`
	Message          string `json:"Message"`
	MessageType      string `json:"MessageType"`
	SigningAlgorithm string `json:"SigningAlgorithm"`
}

// The package takes a concrete *kms.Client, so the stub is injected below the client at its HTTP transport.
type recordingKmsTransport struct {
	requests  []kmsSignRequestBody
	targets   []string
	failWith  int
	signature []byte
}

func (r *recordingKmsTransport) Do(request *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(request.Body)
	var decoded kmsSignRequestBody
	_ = json.Unmarshal(body, &decoded)
	r.requests = append(r.requests, decoded)
	r.targets = append(r.targets, request.Header.Get("X-Amz-Target"))

	status := http.StatusOK
	responseBody := `{"Signature":"` + base64.StdEncoding.EncodeToString(r.signature) + `"}`
	if r.failWith != 0 {
		status = r.failWith
		responseBody = `{"__type":"KMSInternalException","message":"stubbed failure"}`
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/x-amz-json-1.1"}},
		Body:       io.NopCloser(bytes.NewBufferString(responseBody)),
	}, nil
}

func newStubbedProvider(transport *recordingKmsTransport, settings KmsSettings) *kmsTokenProvider {
	settings.KmsClient = kms.New(kms.Options{
		Region:     "eu-west-1",
		HTTPClient: transport,
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "AKIDSTATIC", SecretAccessKey: "static-secret"}, nil
		}),
		RetryMaxAttempts: 1,
	})
	provider := NewTokenProvider(settings).(*kmsTokenProvider)
	provider.clock = func() time.Time { return fixedNow }
	return provider
}

func fixtureSettings() KmsSettings {
	return KmsSettings{ClientId: "sc_fixture", KeyId: "arn:aws:kms:eu-west-1:000000000000:key/fixture-key", AccountId: "acc_fixture"}
}

func decodeJwtPart(t *testing.T, part string) map[string]any {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		t.Fatalf("part is not base64url: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("part is not JSON: %v", err)
	}
	return decoded
}

func signedToken(t *testing.T, transport *recordingKmsTransport, settings KmsSettings) string {
	t.Helper()
	token, err := newStubbedProvider(transport, settings).GetToken(context.Background())
	if err != nil {
		t.Fatalf("GetToken failed: %v", err)
	}
	return token
}

func TestGetToken_HeaderHasEdDsaAlgKmsKeyIdAsKidAndAtJwtTyp(t *testing.T) {
	settings := fixtureSettings()
	token := signedToken(t, &recordingKmsTransport{signature: stubSignature}, settings)

	header := decodeJwtPart(t, strings.Split(token, ".")[0])
	expected := map[string]any{"alg": "EdDSA", "kid": settings.KeyId, "typ": "at+jwt"}
	if len(header) != len(expected) {
		t.Fatalf("unexpected header members: %v", header)
	}
	for member, value := range expected {
		if header[member] != value {
			t.Errorf("header %s = %v, want %v", member, header[member], value)
		}
	}
}

func TestGetToken_CallsKmsSignWithEddsaEd25519Sha512RawMessageOverTheJwtSigningInput(t *testing.T) {
	transport := &recordingKmsTransport{signature: stubSignature}
	settings := fixtureSettings()
	token := signedToken(t, transport, settings)

	if len(transport.requests) != 1 {
		t.Fatalf("expected exactly one KMS call, got %d", len(transport.requests))
	}
	if transport.targets[0] != "TrentService.Sign" {
		t.Errorf("KMS target = %q", transport.targets[0])
	}
	request := transport.requests[0]
	if request.SigningAlgorithm != "EDDSA_ED25519_SHA_512" {
		t.Errorf("SigningAlgorithm = %q", request.SigningAlgorithm)
	}
	if request.MessageType != "RAW" {
		t.Errorf("MessageType = %q", request.MessageType)
	}
	if request.KeyId != settings.KeyId {
		t.Errorf("KeyId = %q", request.KeyId)
	}

	parts := strings.Split(token, ".")
	signedMessage, err := base64.StdEncoding.DecodeString(request.Message)
	if err != nil {
		t.Fatalf("Message is not base64: %v", err)
	}
	if string(signedMessage) != parts[0]+"."+parts[1] {
		t.Errorf("KMS signed %q, want header.payload %q", signedMessage, parts[0]+"."+parts[1])
	}
}

func TestGetToken_TokenIsHeaderPayloadAndBase64UrlOfTheKmsSignatureWithoutPadding(t *testing.T) {
	token := signedToken(t, &recordingKmsTransport{signature: stubSignature}, fixtureSettings())

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token must have 3 parts, got %d", len(parts))
	}
	if parts[2] != base64.RawURLEncoding.EncodeToString(stubSignature) {
		t.Errorf("signature part = %q", parts[2])
	}
}

func TestGetToken_PayloadClaimsWithDefaultIssuer(t *testing.T) {
	token := signedToken(t, &recordingKmsTransport{signature: stubSignature}, fixtureSettings())

	payload := decodeJwtPart(t, strings.Split(token, ".")[1])
	expected := map[string]any{
		"iss":       "https://acc_fixture.api.authress.io/v1/clients/sc_fixture",
		"sub":       "sc_fixture",
		"client_id": "sc_fixture",
		"aud":       "acc_fixture.accounts.authress.io",
		"scope":     "openid",
		"iat":       float64(fixedNow.Unix()),
		"exp":       float64(fixedNow.Add(24 * time.Hour).Unix()),
	}
	if len(payload) != len(expected) {
		t.Fatalf("unexpected payload members: %v", payload)
	}
	for member, value := range expected {
		if payload[member] != value {
			t.Errorf("payload %s = %v, want %v", member, payload[member], value)
		}
	}
}

func TestGetToken_IssuerUrlSettingIsUsedVerbatimIncludingScheme(t *testing.T) {
	settings := fixtureSettings()
	settings.IssuerUrl = "https://auth.example.com"
	token := signedToken(t, &recordingKmsTransport{signature: stubSignature}, settings)

	payload := decodeJwtPart(t, strings.Split(token, ".")[1])
	if payload["iss"] != "https://auth.example.com/v1/clients/sc_fixture" {
		t.Errorf("iss = %v", payload["iss"])
	}
}

func TestGetToken_CachesTokenUntilWithinOneHourOfExpiry(t *testing.T) {
	transport := &recordingKmsTransport{signature: stubSignature}
	now := fixedNow
	provider := newStubbedProvider(transport, fixtureSettings())
	provider.clock = func() time.Time { return now }

	if _, err := provider.GetToken(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = fixedNow.Add(23*time.Hour - time.Second)
	if _, err := provider.GetToken(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(transport.requests) != 1 {
		t.Fatalf("expected 1 KMS call within cache window, got %d", len(transport.requests))
	}

	now = fixedNow.Add(23 * time.Hour)
	if _, err := provider.GetToken(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(transport.requests) != 2 {
		t.Fatalf("expected a second KMS call once within one hour of expiry, got %d", len(transport.requests))
	}
}

func TestGetToken_KmsFailureReturnsWrappedSigningErrorAndCachesNothing(t *testing.T) {
	transport := &recordingKmsTransport{failWith: http.StatusInternalServerError}
	provider := newStubbedProvider(transport, fixtureSettings())

	token, err := provider.GetToken(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if token != "" {
		t.Errorf("token = %q, want empty", token)
	}
	if !strings.HasPrefix(err.Error(), "kms: signing failed: ") {
		t.Errorf("error = %v", err)
	}
	if provider.cachedToken != "" {
		t.Error("failed signing must not cache a token")
	}
}
