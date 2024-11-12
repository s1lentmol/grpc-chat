package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/s1lentmol/grpc-chat/internal/database"
	"github.com/s1lentmol/grpc-chat/internal/domain/entity"
	domainRepo "github.com/s1lentmol/grpc-chat/internal/domain/repository"
)

type PostgresUserRepository struct {
	db database.Database
}

func NewPostgresUserRepository(db database.Database) domainRepo.UserRepository {
	return &PostgresUserRepository{
		db: db,
	}
}

func (r *PostgresUserRepository) AddUser(ctx context.Context, user *entity.User) (*entity.User, error) {
	query := "INSERT INTO users (created_at, username, password) VALUES ($1, $2, $3) RETURNING *"

	row := r.db.QueryRowContext(ctx, query, user.CreatedAt, user.Username, user.Password)

	var roleID int
	if err := row.Scan(&user.ID, &user.CreatedAt, &user.Username, &user.Password, &roleID); err != nil {
		return nil, fmt.Errorf("failed to add user: %w", err)
	}

	query = "SELECT name FROM roles WHERE id = $1"
	row = r.db.QueryRowContext(ctx, query, roleID)

	if err := row.Scan(&user.Role); err != nil {
		return nil, fmt.Errorf("failed to get role name: %w", err)
	}

	return user, nil
}

func (r *PostgresUserRepository) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := `
		SELECT u.id, u.created_at, u.username, u.password, r.name
		FROM users u
		LEFT JOIN roles r ON u.role_id = r.id
		WHERE username = $1
	`

	row := r.db.QueryRowContext(ctx, query, username)

	var user entity.User
	if err := row.Scan(&user.ID, &user.CreatedAt, &user.Username, &user.Password, &user.Role); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return &user, nil
}
