package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := strings.TrimSpace(headers.Get("Authorization"))
	if authHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	token, found := strings.CutPrefix(authHeader, "Bearer")
	if !found {
		return "", errors.New("authorization header must start with Bearer")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("bearer token is empty")
	}

	return token, nil
}
