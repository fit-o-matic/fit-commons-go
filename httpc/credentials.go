package httpc

import (
	"context"
	"encoding/base64"
)

// StaticToken provides a fixed bearer token.
type StaticToken string

func (t StaticToken) Credentials(ctx context.Context) (string, error) {
	return "Bearer " + string(t), nil
}

// BasicAuth provides HTTP Basic Authentication.
type BasicAuth struct {
	Username string
	Password string
}

func (b BasicAuth) Credentials(ctx context.Context) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(b.Username + ":" + b.Password))
	return "Basic " + encoded, nil
}

// TokenFunc is a function that returns a token dynamically.
// Use this for OAuth2 token refresh or vault integration.
type TokenFunc func(ctx context.Context) (string, error)

func (f TokenFunc) Credentials(ctx context.Context) (string, error) {
	token, err := f(ctx)
	if err != nil {
		return "", err
	}
	return "Bearer " + token, nil
}
