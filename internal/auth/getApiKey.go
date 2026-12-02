package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := strings.TrimSpace(headers.Get("Authorization"))
	if authHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	apiKey, found := strings.CutPrefix(authHeader, "ApiKey")
	if !found {
		return "", errors.New("authorization header must start with ApiKey")
	}

	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return "", errors.New("api key is empty")
	}

	return apiKey, nil
}
