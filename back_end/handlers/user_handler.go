package handlers

import (
	"Squirm/back_end/services"
	"Squirm/back_end/types"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type UpdateUsernameRequest struct {
	Username string `json:"username" binding:"required"`
}

type UserResponse struct {
	ID        int64          `json:"id"`
	Username  string         `json:"username"`
	CreatedAt types.Datetime `json:"created_at"`
}

func toUserResponse(user *types.User) UserResponse {
	return UserResponse{ID: user.ID, Username: user.Username, CreatedAt: user.CreatedAt}
}

// Map service errors to HTTP responses.
func handleUserServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidUsername),
		errors.Is(err, services.ErrInvalidUserID):

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, services.ErrUsernameTaken):
		c.JSON(http.StatusConflict, gin.H{
			"error": "username already taken",
		})

	case errors.Is(err, services.ErrCognitoSubTaken):
		c.JSON(http.StatusConflict, gin.H{
			"error": "user identity already registered",
		})

	case errors.Is(err, services.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}
}

// GET /users/me
func (handler *UserHandler) GetCurrentUser(ginContext *gin.Context) {
	userID, ok := getAuthenticatedUserID(ginContext)
	if !ok {
		return
	}

	user, err := handler.userService.GetUserByID(ginContext.Request.Context(), userID)

	if err != nil {
		handleUserServiceError(ginContext, err)
		return
	}

	ginContext.JSON(http.StatusOK, toUserResponse(user))
}

// GET /users/:id
func (handler *UserHandler) GetUserProfile(ginContext *gin.Context) {
	userID, err := strconv.ParseInt(ginContext.Param("id"), 10, 64)

	if err != nil || userID <= 0 {
		ginContext.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	user, err := handler.userService.GetUserByID(ginContext.Request.Context(), userID)

	if err != nil {
		handleUserServiceError(ginContext, err)
		return
	}

	ginContext.JSON(http.StatusOK, toUserResponse(user))
}

// PATCH /users/me
func (handler *UserHandler) UpdateCurrentUser(ginContext *gin.Context) {
	userID, ok := getAuthenticatedUserID(ginContext)
	if !ok {
		return
	}

	var request UpdateUsernameRequest
	if err := ginContext.ShouldBindJSON(&request); err != nil {
		ginContext.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	updatedUser, err := handler.userService.UpdateUsername(ginContext.Request.Context(), userID, request.Username)

	if err != nil {
		handleUserServiceError(ginContext, err)
		return
	}
	ginContext.JSON(http.StatusOK, toUserResponse(updatedUser))
}
