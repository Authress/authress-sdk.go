package apis

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/authress/authress-sdk.go/utilities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Blank import to satisfy compiler if utilities.FormFile is only used in type position.
var _ = utilities.FormFile{}

type mockTokenProvider struct {
	token string
}

func (m *mockTokenProvider) GetToken(ctx context.Context) (string, error) {
	return m.token, nil
}

func TestPrepareRequest_SetsAuthorizationHeader(t *testing.T) {
	provider := &mockTokenProvider{token: "test-token-abc"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	serverURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	client := &HttpClient{
		ClientConfiguration: &Configuration{
			Host:    serverURL.Host,
			Scheme:  serverURL.Scheme,
			Version: "1.0.0",
		},
		InternalClient: http.DefaultClient,
		TokenProvider:  provider,
	}

	req, err := client.prepareRequest(
		context.Background(),
		"/test-path",
		http.MethodGet,
		nil,
		make(map[string]string),
		url.Values{},
		url.Values{},
		[]utilities.FormFile{},
	)

	require.NoError(t, err)
	assert.Equal(t, "Bearer test-token-abc", req.Header.Get("Authorization"))
}
