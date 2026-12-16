package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientAccessKey_UnmarshalReadsAlgorithmAndPublicKey(t *testing.T) {
	var key ClientAccessKey

	err := json.Unmarshal([]byte(`{"algorithm":"RS512","publicKey":"pem-value"}`), &key)

	require.NoError(t, err)
	assert.True(t, key.HasAlgorithm())
	assert.Equal(t, "RS512", key.GetAlgorithm())
	assert.True(t, key.HasPublicKey())
	assert.Equal(t, "pem-value", key.GetPublicKey())
}

func TestClientAccessKey_MarshalIncludesAlgorithmAndPublicKeyWhenSet(t *testing.T) {
	key := NewClientAccessKey()
	key.SetAlgorithm("RS512")
	key.SetPublicKey("pem-value")

	body, err := json.Marshal(key)

	require.NoError(t, err)
	assert.JSONEq(t, `{"algorithm":"RS512","publicKey":"pem-value"}`, string(body))
}

func TestClientAccessKey_MarshalOmitsAlgorithmAndPublicKeyWhenUnset(t *testing.T) {
	body, err := json.Marshal(NewClientAccessKey())

	require.NoError(t, err)
	assert.Equal(t, `{}`, string(body))
}

func TestClientAccessKey_AlgorithmOutsideEnumRoundTripsWithoutError(t *testing.T) {
	var key ClientAccessKey

	err := json.Unmarshal([]byte(`{"algorithm":"ML-DSA-44"}`), &key)
	require.NoError(t, err)
	assert.Equal(t, "ML-DSA-44", key.GetAlgorithm())

	body, err := json.Marshal(key)
	require.NoError(t, err)
	assert.Equal(t, `{"algorithm":"ML-DSA-44"}`, string(body))
}
