package service

import (
	"context"
	"time"

	dbpkg "masa/db/sqlc"
	"masa/internal/repository"

	"github.com/go-playground/validator/v10"
)

type UserService struct {
	repo     *repository.UserRepository
	validate *validator.Validate
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo:     repo,
		validate: validator.New(),
	}
}

func (s *UserService) CreateUser(ctx context.Context, name string, dob time.Time) (int64, error) {
	if err := s.validate.Var(name, "required"); err != nil {
		return 0, err
	}

	result, err := s.repo.CreateUser(ctx, name, dob)
	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id int32) (*dbpkg.User, int, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, 0, err
	}

	age := calculateAge(user.Dob)
	return &user, age, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]dbpkg.User, []int, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, nil, err
	}

	ages := make([]int, len(users))
	for i, user := range users {
		ages[i] = calculateAge(user.Dob)
	}

	return users, ages, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) error {
	if err := s.validate.Var(name, "required"); err != nil {
		return err
	}

	return s.repo.UpdateUser(ctx, id, name, dob)
}

func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}
