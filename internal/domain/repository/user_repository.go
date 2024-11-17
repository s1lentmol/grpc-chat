package repository

import (
	"context"

	"github.com/s1lentmol/grpc-chat/internal/domain/entity"
)

// UserRepository defines the interface for user data management.
// This follows the Repository pattern from Clean Architecture.
type UserRepository interface {
	// AddUser adds a new user to the database.
	AddUser(ctx context.Context, user *entity.User) (*entity.User, error)

	// GetUserByUsername retrieves a user from the database by their username.
	GetUserByUsername(ctx context.Context, username string) (*entity.User, error)
}
