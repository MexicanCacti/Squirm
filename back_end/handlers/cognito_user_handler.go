package handlers

import (
	"Squirm/back_end/services"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type CognitoUserHandler struct {
	authenticationService *services.AuthenticationService
	userService           *services.UserService
}

func NewCognitoUserHandler(authenticationService *services.AuthenticationService, userService *services.UserService) *CognitoUserHandler {
	return &CognitoUserHandler{authenticationService: authenticationService, userService: userService}
}

type CognitoUserRequest struct {
	Username string `json:"username" binding:"required"`
}

func (handler *CognitoUserHandler) LinkUser(ginContext *gin.Context) {
	authorization := ginContext.GetHeader("Authorization")
	parts := strings.Fields(authorization)

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") {

		ginContext.JSON(
			http.StatusUnauthorized,
			gin.H{"error": "missing or invalid bearer token"},
		)
		return
	}

	cognitoSub, err := handler.authenticationService.VerifyToken(ginContext.Request.Context(), parts[1])
	if err != nil {
		if errors.Is(err, services.ErrInvalidToken) {
			ginContext.JSON(
				http.StatusUnauthorized,
				gin.H{"error": "invalid access token"},
			)
		} else {
			ginContext.JSON(
				http.StatusServiceUnavailable,
				gin.H{"error": "token verification unavailable"},
			)
		}
		return
	}

	existingUser, err := handler.userService.GetUserByCognitoSub(ginContext.Request.Context(), cognitoSub)

	if err == nil {
		ginContext.JSON(http.StatusOK, toUserResponse(existingUser))
		return
	}

	if !errors.Is(err, services.ErrUserNotFound) {
		ginContext.JSON(
			http.StatusInternalServerError,
			gin.H{"error": "failed to retrieve user profile"},
		)
		return
	}

	var createProfileRequest CognitoUserRequest
	if err := ginContext.ShouldBindJSON(&createProfileRequest); err != nil {
		ginContext.JSON(http.StatusBadRequest, gin.H{"error": "invalid username request"})
		return
	}

	createdUser, err := handler.userService.CreateUser(ginContext.Request.Context(), createProfileRequest.Username, cognitoSub)

	if err != nil {
		if errors.Is(err, services.ErrCognitoSubTaken) {
			existingUser, lookupErr :=
				handler.userService.GetUserByCognitoSub(
					ginContext.Request.Context(),
					cognitoSub,
				)

			if lookupErr == nil {
				ginContext.JSON(
					http.StatusOK,
					toUserResponse(existingUser),
				)
				return
			}

			ginContext.JSON(
				http.StatusInternalServerError,
				gin.H{"error": "failed to retrieve provisioned profile"},
			)
			return
		}

		handleUserServiceError(ginContext, err)
		return
	}

	ginContext.JSON(http.StatusCreated, toUserResponse(createdUser))
}
