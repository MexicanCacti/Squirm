package tests

import (
	"Squirm/back_end/handlers"
	"Squirm/back_end/repository"
	"Squirm/back_end/router"
	"Squirm/back_end/services"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"database/sql"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func setupUserTestRouter(
	t *testing.T,
	userID int64,
) (*gin.Engine, *sql.DB) {
	t.Helper()

	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	service := services.NewUserService(repo)
	handler := handlers.NewUserHandler(service)

	gin.SetMode(gin.TestMode)

	ginRouter := gin.New()

	testAuth := func(c *gin.Context) {
		c.Set("userID", userID)
		c.Next()
	}

	router.RegisterUserRoutes(
		ginRouter,
		handler,
		testAuth,
	)

	return ginRouter, db
}

func TestUserHandlerGetCurrentUser(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	user := createTestUser(t, repo, db)

	r, _ := setupUserTestRouter(t, user.ID)

	response := executeRequest(
		r,
		http.MethodGet,
		"/users/me",
		nil,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected 200, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	var result struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}

	if err := json.Unmarshal(
		response.Body.Bytes(),
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result.ID != user.ID {
		t.Errorf(
			"expected ID %d, got %d",
			user.ID,
			result.ID,
		)
	}

	if result.Username != user.Username {
		t.Errorf("unexpected username")
	}

	// Cognito identifier should not be exposed.
	var raw map[string]any

	if err := json.Unmarshal(
		response.Body.Bytes(),
		&raw,
	); err != nil {
		t.Fatal(err)
	}

	if _, exists := raw["cognito_sub"]; exists {
		t.Error("response exposed Cognito identifier")
	}
}

func TestUserHandlerGetUserProfile(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	user := createTestUser(t, repo, db)

	r, _ := setupUserTestRouter(t, user.ID)

	response := executeRequest(
		r,
		http.MethodGet,
		fmt.Sprintf("/users/%d", user.ID),
		nil,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected 200, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	var result struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}

	if err := json.Unmarshal(
		response.Body.Bytes(),
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result.ID != user.ID {
		t.Errorf("incorrect user returned")
	}
}

func TestUserHandlerGetUserProfileNotFound(t *testing.T) {
	r, _ := setupUserTestRouter(t, 1)

	response := executeRequest(
		r,
		http.MethodGet,
		"/users/999999999",
		nil,
	)

	if response.Code != http.StatusNotFound {
		t.Errorf(
			"expected 404, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestUserHandlerGetUserProfileInvalidID(t *testing.T) {
	r, _ := setupUserTestRouter(t, 1)

	testCases := []string{
		"abc",
		"-1",
		"0",
		"1.5",
		"999999999999999999999",
	}

	for _, id := range testCases {
		t.Run(id, func(t *testing.T) {
			response := executeRequest(
				r,
				http.MethodGet,
				"/users/"+id,
				nil,
			)

			if response.Code != http.StatusBadRequest {
				t.Errorf(
					"expected 400, got %d",
					response.Code,
				)
			}
		})
	}
}

func TestUserHandlerUpdateCurrentUser(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	user := createTestUser(t, repo, db)

	r, _ := setupUserTestRouter(t, user.ID)

	newUsername := "updated_" + uuid.NewString()

	body, err := json.Marshal(map[string]string{
		"username": newUsername,
	})
	if err != nil {
		t.Fatal(err)
	}

	response := executeRequest(
		r,
		http.MethodPatch,
		"/users/me",
		body,
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected 200, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}

	// Verify persistence.
	var storedUsername string

	err = db.QueryRowContext(
		context.Background(),
		"SELECT username FROM users WHERE id = $1",
		user.ID,
	).Scan(&storedUsername)

	if err != nil {
		t.Fatal(err)
	}

	if storedUsername != newUsername {
		t.Errorf(
			"expected %q, got %q",
			newUsername,
			storedUsername,
		)
	}
}

func TestUserHandlerUpdateInvalidUsername(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	user := createTestUser(t, repo, db)

	r, _ := setupUserTestRouter(t, user.ID)

	body := []byte(`{"username":"   "}`)

	response := executeRequest(
		r,
		http.MethodPatch,
		"/users/me",
		body,
	)

	if response.Code != http.StatusBadRequest {
		t.Errorf(
			"expected 400, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestUserHandlerUpdateDuplicateUsername(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)

	userA := createTestUser(t, repo, db)
	userB := createTestUser(t, repo, db)

	r, _ := setupUserTestRouter(t, userB.ID)

	body, err := json.Marshal(map[string]string{
		"username": userA.Username,
	})
	if err != nil {
		t.Fatal(err)
	}

	response := executeRequest(
		r,
		http.MethodPatch,
		"/users/me",
		body,
	)

	if response.Code != http.StatusConflict {
		t.Errorf(
			"expected 409, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestUserHandlerUpdateMalformedJSON(t *testing.T) {
	r, _ := setupUserTestRouter(t, 1)

	body := []byte(`{"username":}`)

	response := executeRequest(
		r,
		http.MethodPatch,
		"/users/me",
		body,
	)

	if response.Code != http.StatusBadRequest {
		t.Errorf(
			"expected 400, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}
}

func TestUserHandlerUnauthenticated(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewUserRepository(db)
	service := services.NewUserService(repo)
	handler := handlers.NewUserHandler(service)

	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Intentionally omit authentication middleware.
	r.GET("/users/me", handler.GetCurrentUser)

	response := executeRequest(
		r,
		http.MethodGet,
		"/users/me",
		nil,
	)

	if response.Code != http.StatusUnauthorized {
		t.Errorf(
			"expected 401, got %d: %s",
			response.Code,
			response.Body.String(),
		)
	}
}
