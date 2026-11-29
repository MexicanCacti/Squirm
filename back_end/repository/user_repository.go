package repository

import (
	"Squirm/back_end/types"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (userRepository *UserRepository) CreateUser(ctx context.Context, user *types.User) (*types.User, error) {

	if user == nil {
		return nil, errors.New("user param missing")
	}

	createQuery :=
		`
	INSERT INTO users(cognito_sub, username)
	VALUES($1, $2)
	RETURNING id, created_at
	`

	err := userRepository.db.QueryRowContext(ctx, createQuery, user.CognitoSub, user.Username).Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (userRepository *UserRepository) GetUserByID(ctx context.Context, userID int64) (*types.User, error) {
	var cognitoSub sql.NullString
	searchQuery :=
		`
	SELECT id, cognito_sub, username, created_at
	FROM users
	WHERE id = $1
	`

	user := &types.User{}

	err := userRepository.db.QueryRowContext(ctx, searchQuery, userID).Scan(&user.ID, &cognitoSub, &user.Username, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user %d: %w", userID, err)
	}
	if cognitoSub.Valid {
		user.CognitoSub = cognitoSub.String
	}

	return user, nil
}

func (userRepository *UserRepository) GetUserByCognitoSub(ctx context.Context, cognitoSub string) (*types.User, error) {

	searchQuery :=
		`
	SELECT id, cognito_sub, username, created_at
	FROM users
	WHERE cognito_sub = $1
	`

	user := &types.User{}

	err := userRepository.db.QueryRowContext(ctx, searchQuery, cognitoSub).Scan(&user.ID, &user.CognitoSub, &user.Username, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user by cognito: %v, %w", cognitoSub, err)
	}

	return user, nil
}

func (userRepository *UserRepository) GetUserByUsername(ctx context.Context, username string) (*types.User, error) {
	var cognitoSub sql.NullString
	searchQuery :=
		`
	SELECT id, cognito_sub, username, created_at
	FROM users
	WHERE username = $1
	`

	user := &types.User{}

	err := userRepository.db.QueryRowContext(ctx, searchQuery, username).Scan(&user.ID, &cognitoSub, &user.Username, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve user by username: %v, %w", username, err)
	}
	if cognitoSub.Valid {
		user.CognitoSub = cognitoSub.String
	}
	return user, nil
}

func (userRepository *UserRepository) UpdateUser(ctx context.Context, userID int64, username string) (*types.User, error) {
	var cognitoSub sql.NullString
	updateQuery :=
		`
	UPDATE users
	SET username = $1
	WHERE id = $2
	RETURNING id, cognito_sub, username, created_at
	`

	user := &types.User{}

	err := userRepository.db.QueryRowContext(ctx, updateQuery, username, userID).Scan(&user.ID, &cognitoSub, &user.Username, &user.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	if cognitoSub.Valid {
		user.CognitoSub = cognitoSub.String
	}
	return user, nil
}
