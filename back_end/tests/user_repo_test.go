package tests

import (
	"Squirm/back_end/repository"
	"Squirm/back_end/types"

	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Creates a unique test user and registers cleanup.
func createTestUser(
	t *testing.T,
	repo *repository.UserRepository,
	db *sql.DB,
) *types.User {
	t.Helper()

	username := "testuser_" + uuid.NewString()
	cognitoSub := uuid.NewString()

	user := &types.User{
		Username:   username,
		CognitoSub: cognitoSub,
	}

	createdUser, err := repo.CreateUser(
		context.Background(),
		user,
	)

	if err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := db.ExecContext(
			ctx,
			"DELETE FROM users WHERE id = $1",
			createdUser.ID,
		)

		if err != nil {
			t.Errorf(
				"failed to clean up user %d: %v",
				createdUser.ID,
				err,
			)
		}
	})

	return createdUser
}

// Verify a user can be created.
func TestUserRepositoryCreateUser(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	user := createTestUser(t, repo, db)

	if user.ID <= 0 {
		t.Error("expected database-generated user ID")
	}

	if user.Username == "" {
		t.Error("expected nonempty username")
	}

	if user.CognitoSub == "" {
		t.Error("expected nonempty Cognito identifier")
	}

	// Verify persistence independently of the returned object.
	var count int

	err := db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM users WHERE id = $1",
		user.ID,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Errorf("expected 1 user record, got %d", count)
	}
}

// Retrieve a user using their internal numeric ID.
func TestUserRepositoryGetUserByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	created := createTestUser(t, repo, db)

	retrieved, err := repo.GetUserByID(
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

	if retrieved.CognitoSub != created.CognitoSub {
		t.Errorf("Cognito identifiers do not match")
	}
}

// Retrieve a user using their Cognito sub.
func TestUserRepositoryGetUserByCognitoSub(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	created := createTestUser(t, repo, db)

	retrieved, err := repo.GetUserByCognitoSub(
		context.Background(),
		created.CognitoSub,
	)

	if err != nil {
		t.Fatal(err)
	}

	if retrieved.ID != created.ID {
		t.Errorf(
			"expected user ID %d, got %d",
			created.ID,
			retrieved.ID,
		)
	}
}

// Retrieve a user using their username.
func TestUserRepositoryGetUserByUsername(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	created := createTestUser(t, repo, db)

	retrieved, err := repo.GetUserByUsername(
		context.Background(),
		created.Username,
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
}

// Update an existing user's username.
func TestUserRepositoryUpdateUser(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	created := createTestUser(t, repo, db)

	newUsername := "updated_" + uuid.NewString()

	updated, err := repo.UpdateUser(
		context.Background(),
		created.ID,
		newUsername,
	)

	if err != nil {
		t.Fatal(err)
	}

	if updated.Username != newUsername {
		t.Errorf(
			"expected username %q, got %q",
			newUsername,
			updated.Username,
		)
	}

	// Verify the update was persisted.
	retrieved, err := repo.GetUserByID(
		context.Background(),
		created.ID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if retrieved.Username != newUsername {
		t.Errorf("username update was not persisted")
	}

	if retrieved.CognitoSub != created.CognitoSub {
		t.Error("update unexpectedly modified Cognito identifier")
	}
}

// Verify duplicate usernames are rejected.
func TestUserRepositoryDuplicateUsername(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	existing := createTestUser(t, repo, db)

	duplicate := &types.User{
		Username:   existing.Username,
		CognitoSub: uuid.NewString(),
	}

	_, err := repo.CreateUser(
		context.Background(),
		duplicate,
	)

	if err == nil {
		t.Fatal("expected duplicate username to be rejected")
	}

	// Verify only the original user exists.
	var count int

	err = db.QueryRowContext(
		context.Background(),
		"SELECT COUNT(*) FROM users WHERE username = $1",
		existing.Username,
	).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Errorf(
			"expected 1 user with username, got %d",
			count,
		)
	}
}

// Verify duplicate Cognito identifiers are rejected.
func TestUserRepositoryDuplicateCognitoSub(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	existing := createTestUser(t, repo, db)

	duplicate := &types.User{
		Username:   "another_" + uuid.NewString(),
		CognitoSub: existing.CognitoSub,
	}

	_, err := repo.CreateUser(
		context.Background(),
		duplicate,
	)

	if err == nil {
		t.Fatal("expected duplicate Cognito sub to be rejected")
	}
}

// Verify nonexistent user IDs return sql.ErrNoRows.
func TestUserRepositoryGetNonexistentUser(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	// Create and remove a user to obtain a guaranteed
	// nonexistent ID for this test.
	created := createTestUser(t, repo, db)

	_, err := db.ExecContext(
		context.Background(),
		"DELETE FROM users WHERE id = $1",
		created.ID,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = repo.GetUserByID(
		context.Background(),
		created.ID,
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf(
			"expected sql.ErrNoRows, got %v",
			err,
		)
	}
}

// Verify updating a nonexistent user returns sql.ErrNoRows.
func TestUserRepositoryUpdateNonexistentUser(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	created := createTestUser(t, repo, db)

	_, err := db.ExecContext(
		context.Background(),
		"DELETE FROM users WHERE id = $1",
		created.ID,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = repo.UpdateUser(
		context.Background(),
		created.ID,
		"nonexistent_user",
	)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf(
			"expected sql.ErrNoRows, got %v",
			err,
		)
	}
}

// Verify a user with a NULL Cognito identifier can be retrieved.
// This supports local development before Cognito integration.
func TestUserRepositoryNullableCognitoSub(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewUserRepository(db)

	username := "local_" + uuid.NewString()

	var userID int64

	err := db.QueryRowContext(
		context.Background(),
		`INSERT INTO users (username, cognito_sub)
         VALUES ($1, NULL)
         RETURNING id`,
		username,
	).Scan(&userID)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, err := db.ExecContext(
			context.Background(),
			"DELETE FROM users WHERE id = $1",
			userID,
		)

		if err != nil {
			t.Errorf("cleanup failed: %v", err)
		}
	})

	user, err := repo.GetUserByID(
		context.Background(),
		userID,
	)

	if err != nil {
		t.Fatalf(
			"failed to retrieve user with NULL Cognito sub: %v",
			err,
		)
	}

	if user.ID != userID {
		t.Errorf(
			"expected ID %d, got %d",
			userID,
			user.ID,
		)
	}

	if user.CognitoSub != "" {
		t.Errorf(
			"expected empty CognitoSub for NULL database value, got %q",
			user.CognitoSub,
		)
	}
}
