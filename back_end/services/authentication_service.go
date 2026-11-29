package services

import (
	"Squirm/back_end/repository"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/auth"
)

var ErrProfileNotFound = errors.New("Squirm profile not found")

type AuthenticationService struct {
	tokenVerifier  CognitoTokenVerifier
	userRepository *repository.UserRepository
}

func NewAuthenticationService(tokenVerifier CognitoTokenVerifier, userRepository *repository.UserRepository) *AuthenticationService {
	return &AuthenticationService{tokenVerifier: tokenVerifier, userRepository: userRepository}
}

// check cognito access token & ret cognito sub
func (service *AuthenticationService) VerifyToken(ctx context.Context, token string) (string, error) {
	if strings.TrimSpace(token) == "" {
		return "", auth.ErrInvalidToken
	}

	cognitoSub, err := service.tokenVerifier.VerifyAccessToken(ctx, token)
	if err != nil {
		return "", err
	}

	return cognitoSub, nil
}

// check access token & respolve congnito id -> squirm psql userID
func (service *AuthenticationService) AuthenticateToken(ctx context.Context, token string) (int64, error) {
	cognitoSub, err := service.tokenVerifier.VerifyAccessToken(ctx, token)
	if err != nil {
		return 0, err
	}
	user, err := service.userRepository.GetUserByCognitoSub(ctx, cognitoSub)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrProfileNotFound
		}

		return 0, fmt.Errorf(
			"failed to retrieve authenticated user: %w",
			err,
		)
	}

	return user.ID, nil
}

func AuthenticationMiddleware(authenticationService *AuthenticationService) gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		authorization := ginContext.GetHeader("Authorization")
		parts := strings.Fields(authorization)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ginContext.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing/invalid bearer token"})
			return
		}

		userID, err := authenticationService.AuthenticateToken(ginContext.Request.Context(), parts[1])
		if err != nil {
			switch {

			case errors.Is(err, ErrInvalidToken):
				ginContext.AbortWithStatusJSON(
					http.StatusUnauthorized,
					gin.H{
						"error": "invalid or expired access token",
					},
				)

			case errors.Is(err, ErrProfileNotFound):
				ginContext.AbortWithStatusJSON(
					http.StatusForbidden,
					gin.H{
						"error": "Squirm profile not provisioned",
					},
				)

			default:
				ginContext.AbortWithStatusJSON(
					http.StatusServiceUnavailable,
					gin.H{
						"error": "authentication service unavailable",
					},
				)
			}

			return
		}

		ginContext.Set("userID", userID)
		ginContext.Next()
	}
}

func DevelopmentAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Simulate an authenticated user with ID 1.
		c.Set("userID", int64(1))
		c.Next()
	}
}
