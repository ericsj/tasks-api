package httputils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecodeAndValidateLimitReturnsLimitWhenValid(t *testing.T) {
	tests := []struct {
		name, target string
		want         int
	}{
		{"default when missing", "/", 20},
		{"minimum", "/?limit=1", 1},
		{"maximum", "/?limit=100", 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeAndValidateLimit(httptest.NewRequest(http.MethodGet, tt.target, nil))

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDecodeAndValidateLimitReturnsErrorWhenInvalid(t *testing.T) {
	tests := []struct {
		name, target string
		wantErr      error
	}{
		{"not a number", "/?limit=abc", InvalidLimitErr},
		{"below minimum", "/?limit=0", InvalidLimitRangeErr},
		{"above maximum", "/?limit=101", InvalidLimitRangeErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeAndValidateLimit(httptest.NewRequest(http.MethodGet, tt.target, nil))

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Zero(t, got)
		})
	}
}
