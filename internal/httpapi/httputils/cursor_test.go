package httputils

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeCursorReturnsUnpaddedBase64(t *testing.T) {
	assert.Equal(t, "MTA", EncodeCursor(10))
}

func TestDecodeCursorReturnsOriginalValueOfEncodedCursor(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?cursor="+EncodeCursor(10), nil)

	got, err := DecodeCursor(req)

	require.NoError(t, err)
	assert.Equal(t, 10, got)
}

func TestDecodeCursorReturnsZeroWhenCursorIsMissing(t *testing.T) {
	got, err := DecodeCursor(httptest.NewRequest(http.MethodGet, "/", nil))

	require.NoError(t, err)
	assert.Zero(t, got)
}

func TestDecodeCursorReturnsErrInvalidCursorWhenCursorIsInvalid(t *testing.T) {
	tests := []struct{ name, cursor string }{
		{"not base64", "!"},
		{"not a number", base64.RawURLEncoding.EncodeToString([]byte("abc"))},
		{"zero", EncodeCursor(0)},
		{"negative number", EncodeCursor(-1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?cursor="+tt.cursor, nil)

			got, err := DecodeCursor(req)

			assert.ErrorIs(t, err, ErrInvalidCursor)
			assert.Zero(t, got)
		})
	}
}
