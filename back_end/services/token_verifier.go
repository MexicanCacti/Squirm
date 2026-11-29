package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("Bad token")

type CognitoClaims struct {
	TokenUse string `json:"token_use"`
	ClientID string `json:"client_id"`
	jwt.RegisteredClaims
}

type CognitoTokenVerifier struct {
	issuer   string
	clientID string
	jwks     keyfunc.Keyfunc
}

func NewCognitoTokenVerifier(region string, userPoolID string, clientID string) (*CognitoTokenVerifier, error) {
	if region == "" || userPoolID == "" || clientID == "" {
		return nil, errors.New("missing cognito config")
	}

	if !strings.HasPrefix(userPoolID, region+"_") {
		return nil, errors.New("Cognito user pool region mismatch")
	}

	issuer := fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", region, userPoolID)

	jwksURL := issuer + "/.well-known/jwks.json"

	jwks, err := keyfunc.NewDefaultCtx(context.Background(), []string{jwksURL})

	if err != nil {
		return nil, fmt.Errorf("failed to init Cognito JWKS: %w", err)
	}

	return &CognitoTokenVerifier{issuer: issuer, clientID: clientID, jwks: jwks}, nil
}

func (verifier *CognitoTokenVerifier) VerifyAccessToken(ctx context.Context, tokenString string) (string, error) {
	if strings.TrimSpace(tokenString) == "" {
		return "", ErrInvalidToken
	}

	claims := &CognitoClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, verifier.jwks.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(verifier.issuer), jwt.WithExpirationRequired(), jwt.WithLeeway(30*time.Second))

	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if !token.Valid {
		return "", ErrInvalidToken
	}

	if claims.TokenUse != "access" {
		return "", ErrInvalidToken
	}

	if claims.Subject == "" {
		return "", ErrInvalidToken
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	return claims.Subject, nil
}
