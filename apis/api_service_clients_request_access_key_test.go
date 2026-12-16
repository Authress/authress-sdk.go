package apis

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/authress/authress-sdk.go/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type capturedRequest struct {
	method      string
	path        string
	contentType string
	body        string
}

func newServiceClientsApiAgainst(t *testing.T, status int, responseContentType string, responseBody string) (*ServiceClientsApi, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestBody, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		captured.method = r.Method
		captured.path = r.URL.Path
		captured.contentType = r.Header.Get("Content-Type")
		captured.body = string(requestBody)
		w.Header().Set("Content-Type", responseContentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(responseBody))
	}))
	t.Cleanup(server.Close)

	serverURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	return &ServiceClientsApi{Client: &HttpClient{
		ClientConfiguration: &Configuration{Host: serverURL.Host, Scheme: serverURL.Scheme, Version: "1.0.0"},
		InternalClient:      http.DefaultClient,
	}}, captured
}

func TestRequestAccessKey_SendsPublicKeyAndAlgorithm(t *testing.T) {
	api, captured := newServiceClientsApiAgainst(t, http.StatusCreated, "application/links+json", `{"keyId":"abcd"}`)
	body := models.NewClientAccessKey()
	body.SetPublicKey("MCowBQYDK2VwAyEA")
	body.SetAlgorithm("RS512")

	_, _, err := api.RequestAccessKey(context.Background(), "sc_fixture", body)

	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, captured.method)
	assert.Equal(t, "/v1/clients/sc_fixture/access-keys", captured.path)
	assert.Equal(t, "application/json", captured.contentType)
	assert.JSONEq(t, `{"publicKey":"MCowBQYDK2VwAyEA","algorithm":"RS512"}`, captured.body)
}

func TestRequestAccessKey_NeverSendsReadOnlyProperties(t *testing.T) {
	api, captured := newServiceClientsApiAgainst(t, http.StatusCreated, "application/links+json", `{"keyId":"abcd"}`)
	body := models.NewClientAccessKey()
	body.SetKeyId("abcd")
	body.SetClientId("sc_fixture")
	body.SetGenerationDate(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	body.SetClientSecret("secret")
	body.SetAccessKey("x")
	body.SetPublicKey("MCowBQYDK2VwAyEA")

	_, _, err := api.RequestAccessKey(context.Background(), "sc_fixture", body)

	require.NoError(t, err)
	assert.JSONEq(t, `{"publicKey":"MCowBQYDK2VwAyEA"}`, captured.body)
}

func TestRequestAccessKey_NilBodySendsNoBody(t *testing.T) {
	api, captured := newServiceClientsApiAgainst(t, http.StatusCreated, "application/links+json", `{"keyId":"abcd"}`)

	_, _, err := api.RequestAccessKey(context.Background(), "sc_fixture", nil)

	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, captured.method)
	assert.Equal(t, "", captured.body)
}

func TestRequestAccessKey_ReadsAllResponseProperties(t *testing.T) {
	api, _ := newServiceClientsApiAgainst(t, http.StatusCreated, "application/links+json",
		`{"keyId":"abcd","clientId":"sc_fixture","publicKey":"MCowBQYDK2VwAyEA","algorithm":"EdDSA","generationDate":"2024-01-15T12:00:00.000Z","clientSecret":"secret","accessKey":"sc_fixture.abcd.acc_fixture.key"}`)

	result, _, err := api.RequestAccessKey(context.Background(), "sc_fixture", nil)

	require.NoError(t, err)
	assert.Equal(t, "abcd", result.GetKeyId())
	assert.Equal(t, "sc_fixture", result.GetClientId())
	assert.Equal(t, "MCowBQYDK2VwAyEA", result.GetPublicKey())
	assert.Equal(t, "EdDSA", result.GetAlgorithm())
	assert.True(t, time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC).Equal(result.GetGenerationDate()))
	assert.Equal(t, "secret", result.GetClientSecret())
	assert.Equal(t, "sc_fixture.abcd.acc_fixture.key", result.GetAccessKey())
}

func TestRequestAccessKey_AcceptsResponseWithOnlyKeyId(t *testing.T) {
	api, _ := newServiceClientsApiAgainst(t, http.StatusCreated, "application/links+json", `{"keyId":"abcd"}`)

	result, _, err := api.RequestAccessKey(context.Background(), "sc_fixture", nil)

	require.NoError(t, err)
	assert.Equal(t, "abcd", result.GetKeyId())
	assert.False(t, result.HasClientId())
	assert.False(t, result.HasPublicKey())
	assert.False(t, result.HasAlgorithm())
	assert.False(t, result.HasGenerationDate())
	assert.False(t, result.HasClientSecret())
	assert.False(t, result.HasAccessKey())
}
