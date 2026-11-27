package httputils

import (
	"errors"
	"net/http"
	"strconv"
)

var InvalidLimitErr = errors.New("Error formatting limit param")
var InvalidLimitRangeErr = errors.New("Invalid limit range. Limit should be between 1 and 100")

func DecodeAndValidateLimit(r *http.Request) (int, error) {
	limit := r.URL.Query().Get("limit")
	defaultLimit := 20
	if limit == "" {
		return defaultLimit, nil
	}
	intLimit, err := strconv.Atoi(string(limit))
	if err != nil { return 0, InvalidLimitErr }
	if intLimit < 1 || intLimit > 100 {
		return 0, InvalidLimitRangeErr
	}
	return intLimit, nil
}