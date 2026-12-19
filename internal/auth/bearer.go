package auth

import (
	"fmt"
	"net/http"
)

func GetBearerToken(headers http.Header) (string, error) {
	token := headers.Get("Authorization")
	if len(token) <= 8 {
		return "", fmt.Errorf("error no token associated")
	}

	return token[7:], nil
}