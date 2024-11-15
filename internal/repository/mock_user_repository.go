package repository

import (
	"context"

	"github.com/s1lentmol/grpc-chat/internal/domain/entity"
	"github.com/s1lentmol/grpc-chat/internal/domain/repository"
)

// MockUserRepository is a mock implementation of UserRepository for testing purposes.
type MockUserRepository struct {
	Users          map[int]*entity.User // Map to store users by ID
	LastInsertedID int                  // To simulate auto-increment behavior
}

// NewMockUserRepository creates a new instance of MockUserRepository.
func NewMockUserRepository() repository.UserRepository {
	return &MockUserRepository{
		Users: make(map[int]*entity.User),
	}
}

// AddUser is a mock implementation of AddUser method.
func (m *MockUserRepository) AddUser(ctx context.Context, user *entity.User) (*entity.User, error) {
	m.LastInsertedID++
	user.ID = m.LastInsertedID
	m.Users[user.ID] = user
	return user, nil
}

// GetUserByUsername is a mock implementation of GetUserByUsername method.
func (m *MockUserRepository) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	for _, user := range m.Users {
		if user.Username == username {
			return user, nil
		}
	}

	return nil, nil
}
