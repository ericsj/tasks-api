package auth

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBcryptAdapterComparesPasswordWithGeneratedHash(t *testing.T) {
	adapter := NewBrcyptAdapter()

	hash, err := adapter.GenerateHashFromPassword("abcabcabcabc")

	require.NoError(t, err)
	assert.NoError(t, adapter.CompareHashAndPassword("abcabcabcabc", hash))
	assert.Error(t, adapter.CompareHashAndPassword("wrong password", hash))
}

func TestBcryptAdapterGenerateHashReturnsErrorWhenPasswordExceeds72Bytes(t *testing.T) {
	hash, err := NewBrcyptAdapter().GenerateHashFromPassword(strings.Repeat("a", 73))

	assert.Error(t, err)
	assert.Empty(t, hash)
}
