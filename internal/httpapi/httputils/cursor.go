package httputils

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
)

var ErrInvalidCursor = errors.New("Null or Invalid cursor")

func EncodeCursor(cursor int) string {
	strCursor := strconv.Itoa(cursor)
	return base64.RawURLEncoding.EncodeToString([]byte(strCursor))
}

func DecodeCursor (r *http.Request) (int, error) {
	cursor := r.URL.Query().Get("cursor")
	if cursor == "" { return 0, nil }
	byteListCursor, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil  { return 0, ErrInvalidCursor }
	intCursor, err := strconv.Atoi(string(byteListCursor))
	if err != nil || intCursor <= 0 { return 0, ErrInvalidCursor }
	return intCursor, nil
}