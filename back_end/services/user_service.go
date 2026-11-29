package services

import (
	"Squirm/back_end/repository"
	"Squirm/back_end/types"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrUsernameTaken   = errors.New("username already taken")
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidUserID   = errors.New("invalid user ID")
	ErrCognitoSubTaken = errors.New("Cognito identity already registered")
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func validateUsername(username string) (string, error) {
	username = strings.TrimSpace(username)

	if username == "" {
		return "", fmt.Errorf(
			"%w: username cannot be empty",
			ErrInvalidUsername,
		)
	}

	if len(username) > 100 {
		return "", fmt.Errorf(
			"%w: username exceeds 100 bytes",
			ErrInvalidUsername,
		)
	}

	return username, nil
}

func translateUserError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_username_key":
			return ErrUsernameTaken

		case "users_cognito_sub_key":
			return ErrCognitoSubTaken
		}
	}

	return err
}

func (service *UserService) CreateUser(ctx context.Context, username string, cognitoSub string) (*types.User, error) {
	username, err := validateUsername(username)
	if err != nil {
		return nil, err
	}

	user := &types.User{Username: username, CognitoSub: cognitoSub}

	createdUser, err := service.userRepository.CreateUser(ctx, user)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to create user: %w",
			translateUserError(err),
		)
	}

	return createdUser, nil
}

func (service *UserService) GetUserByID(ctx context.Context, userID int64) (*types.User, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("Invalid user ID")
	}

	user, err := service.userRepository.GetUserByID(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to retrieve user: %w",
			translateUserError(err),
		)
	}

	return user, nil
}

func (service *UserService) GetUserByUsername(ctx context.Context, username string) (*types.User, error) {
	username, err := validateUsername(username)
	if err != nil {
		return nil, err
	}

	user, err := service.userRepository.GetUserByUsername(ctx, username)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to retrieve user: %w",
			translateUserError(err),
		)
	}

	return user, nil
}

func (service *UserService) GetUserByCognitoSub(ctx context.Context, cognitoSub string) (*types.User, error) {
	if strings.TrimSpace(cognitoSub) == "" {
		return nil, errors.New("Cognito sub can't be empty")
	}

	user, err := service.userRepository.GetUserByCognitoSub(ctx, cognitoSub)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to retrieve Cognito user: %w",
			translateUserError(err),
		)
	}

	return user, nil
}

func (service *UserService) UpdateUsername(ctx context.Context, userID int64, username string) (*types.User, error) {
	if userID <= 0 {
		return nil, errors.New("Invalid userID")
	}

	username, err := validateUsername(username)
	if err != nil {
		return nil, err
	}

	updatedUser, err := service.userRepository.UpdateUser(ctx, userID, username)

	if err != nil {
		return nil, fmt.Errorf(
			"failed to update username: %w",
			translateUserError(err),
		)
	}

	return updatedUser, nil
}
