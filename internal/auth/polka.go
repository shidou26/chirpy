package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	header := headers.Get("Authorization")
	if header == "" {
		return "", errors.New("no authorization header included")
	}

	value, ok := strings.CutPrefix(header, "ApiKey ")
	if !ok {
		return "", errors.New("malformed authorization header")
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("malformed authorization header")
	}
	return value, nil
}