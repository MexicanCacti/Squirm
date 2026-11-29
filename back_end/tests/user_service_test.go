package tests

import (
	"Squirm/back_end/repository"
	"Squirm/back_end/services"

	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Register cleanup for a user created during testing.
func registerUserCleanup(
	t *testing.T,
	db *sql.DB,
	userID int64,
) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := db.ExecContext(
			ctx,
			"DELETE FROM users WHERE id = $1",
			userID,
		)

		if err != nil {
			t.Errorf(
				"failed to clean up user %d: %v",
				userID,
				err,
			)
		}
	})
}

// Initialize UserService and its dependencies.
func setupUserService(t *testing.T) (
	*services.UserService,
	*repository.UserRepository,
	*sql.DB,
) {
	t.Helper()

	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)
	service := services.NewUserService(repo)

	return service, repo, db
}

// Verify successful user creation.
func TestUserServiceCreateUser(t *testing.T) {
	service, _, db := setupUserService(t)

	username := "user_" + uuid.NewString()
	cognitoSub := uuid.NewString()

	created, err := service.CreateUser(
		context.Background(),
		username,
		cognitoSub,
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	if created.ID <= 0 {
		t.Error("expected database-generated user ID")
	}

	if created.Username != username {
		t.Errorf(
			"expected username %q, got %q",
			username,
			created.Username,
		)
	}

	if created.CognitoSub != cognitoSub {
		t.Error("Cognito identifier mismatch")
	}

}

// Verify invalid usernames are rejected.
func TestUserServiceInvalidUsername(t *testing.T) {
	service, _, _ := setupUserService(t)

	testCases := []struct {
		name     string
		username string
	}{
		{"empty username", ""},
		{"whitespace username", "   "},
		{"username too long", strings.Repeat("a", 101)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CreateUser(
				context.Background(),
				tc.username,
				uuid.NewString(),
			)

			if !errors.Is(err, services.ErrInvalidUsername) {
				t.Errorf(
					"expected ErrInvalidUsername, got %v",
					err,
				)
			}
		})
	}
}

// Verify duplicate usernames are rejected.
func TestUserServiceDuplicateUsername(t *testing.T) {
	service, _, db := setupUserService(t)

	username := "duplicate_" + uuid.NewString()

	created, err := service.CreateUser(
		context.Background(),
		username,
		uuid.NewString(),
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	_, err = service.CreateUser(
		context.Background(),
		username,
		uuid.NewString(),
	)

	if !errors.Is(err, services.ErrUsernameTaken) {
		t.Errorf(
			"expected ErrUsernameTaken, got %v",
			err,
		)
	}
}

// Verify duplicate Cognito identifiers are rejected.
func TestUserServiceDuplicateCognitoSub(t *testing.T) {
	service, _, db := setupUserService(t)

	cognitoSub := uuid.NewString()

	created, err := service.CreateUser(
		context.Background(),
		"first_"+uuid.NewString(),
		cognitoSub,
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	_, err = service.CreateUser(
		context.Background(),
		"second_"+uuid.NewString(),
		cognitoSub,
	)

	if !errors.Is(err, services.ErrCognitoSubTaken) {
		t.Errorf(
			"expected ErrCognitoSubTaken, got %v",
			err,
		)
	}
}

// Verify retrieval by internal user ID.
func TestUserServiceGetUserByID(t *testing.T) {
	service, _, db := setupUserService(t)

	created, err := service.CreateUser(
		context.Background(),
		"lookup_"+uuid.NewString(),
		uuid.NewString(),
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	retrieved, err := service.GetUserByID(
		context.Background(),
		created.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.ID != created.ID {
		t.Errorf(
			"expected ID %d, got %d",
			created.ID,
			retrieved.ID,
		)
	}

	if retrieved.Username != created.Username {
		t.Errorf(
			"expected username %q, got %q",
			created.Username,
			retrieved.Username,
		)
	}
}

// Verify retrieval by username.
func TestUserServiceGetUserByUsername(t *testing.T) {
	service, _, db := setupUserService(t)

	created, err := service.CreateUser(
		context.Background(),
		"lookup_"+uuid.NewString(),
		uuid.NewString(),
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	retrieved, err := service.GetUserByUsername(
		context.Background(),
		created.Username,
	)
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("retrieved incorrect user")
	}

	if retrieved.Username != created.Username {
		t.Errorf("retrieved incorrect username")
	}
}

// Verify retrieval by Cognito identifier.
func TestUserServiceGetUserByCognitoSub(t *testing.T) {
	service, _, db := setupUserService(t)

	cognitoSub := uuid.NewString()

	created, err := service.CreateUser(
		context.Background(),
		"lookup_"+uuid.NewString(),
		cognitoSub,
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	retrieved, err := service.GetUserByCognitoSub(
		context.Background(),
		cognitoSub,
	)
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("retrieved incorrect user")
	}

	if retrieved.CognitoSub != cognitoSub {
		t.Errorf("retrieved incorrect Cognito identifier")
	}
}

// Verify username updates are persisted.
func TestUserServiceUpdateUsername(t *testing.T) {
	service, _, db := setupUserService(t)

	created, err := service.CreateUser(
		context.Background(),
		"original_"+uuid.NewString(),
		uuid.NewString(),
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	newUsername := "updated_" + uuid.NewString()

	updated, err := service.UpdateUsername(
		context.Background(),
		created.ID,
		newUsername,
	)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Username != newUsername {
		t.Errorf(
			"expected %q, got %q",
			newUsername,
			updated.Username,
		)
	}

	retrieved, err := service.GetUserByID(
		context.Background(),
		created.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.Username != newUsername {
		t.Error("username update was not persisted")
	}

	if retrieved.CognitoSub != created.CognitoSub {
		t.Error("username update modified Cognito identifier")
	}
}

// Verify invalid usernames cannot be used during updates.
func TestUserServiceUpdateInvalidUsername(t *testing.T) {
	service, _, db := setupUserService(t)

	created, err := service.CreateUser(
		context.Background(),
		"original_"+uuid.NewString(),
		uuid.NewString(),
	)
	if err != nil {
		t.Fatal(err)
	}

	registerUserCleanup(t, db, created.ID)

	testCases := []struct {
		name     string
		username string
	}{
		{"empty username", ""},
		{"whitespace username", "   "},
		{"username too long", strings.Repeat("a", 101)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.UpdateUsername(
				context.Background(),
				created.ID,
				tc.username,
			)

			if !errors.Is(err, services.ErrInvalidUsername) {
				t.Errorf(
					"expected ErrInvalidUsername, got %v",
					err,
				)
			}
		})
	}

	// Verify failed updates did not modify the username.
	retrieved, err := service.GetUserByID(
		context.Background(),
		created.ID,
	)
	if err != nil {
		t.Fatal(err)
	}

	if retrieved.Username != created.Username {
		t.Error("invalid update modified the username")
	}
}

// Verify invalid user IDs are rejected.
func TestUserServiceInvalidUserID(t *testing.T) {
	service, _, _ := setupUserService(t)

	_, err := service.GetUserByID(
		context.Background(),
		-1,
	)

	if !errors.Is(err, services.ErrInvalidUserID) {
		t.Errorf(
			"expected ErrInvalidUserID, got %v",
			err,
		)
	}
}

// Verify nonexistent users return ErrUserNotFound.
func TestUserServiceNonexistentUser(t *testing.T) {
	service, _, _ := setupUserService(t)

	_, err := service.GetUserByID(
		context.Background(),
		999999999,
	)

	if !errors.Is(err, services.ErrUserNotFound) {
		t.Errorf(
			"expected ErrUserNotFound, got %v",
			err,
		)
	}
}
