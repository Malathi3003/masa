package repository

import (
	"context"
	"database/sql"
	"time"

	dbpkg "masa/db/sqlc" // alias import
)

type UserRepository struct {
	q *dbpkg.Queries
}

func NewUserRepository(conn *sql.DB) *UserRepository {
	return &UserRepository{
		q: dbpkg.New(conn),
	}
}

// CreateUser adds a new user
func (r *UserRepository) CreateUser(ctx context.Context, name string, dob time.Time) (sql.Result, error) {
	params := dbpkg.CreateUserParams{
		Name: name,
		Dob:  dob,
	}
	return r.q.CreateUser(ctx, params)
}

// GetUserByID fetches a user by ID
func (r *UserRepository) GetUserByID(ctx context.Context, id int32) (dbpkg.User, error) {
	return r.q.GetUserByID(ctx, id)
}

// ListUsers retrieves all users
func (r *UserRepository) ListUsers(ctx context.Context) ([]dbpkg.User, error) {
	return r.q.ListUsers(ctx)
}

// UpdateUser modifies user info
func (r *UserRepository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) error {
	params := dbpkg.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	}
	return r.q.UpdateUser(ctx, params)
}

// DeleteUser removes a user
func (r *UserRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}
