package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"sentinel-api/internal/model"
	"sentinel-api/internal/repository"
)

var (
	ErrInvalidUser  = errors.New("data pengguna tidak valid")
	ErrEmailExists  = errors.New("email sudah digunakan")
	ErrUserNotFound = errors.New("pengguna tidak ditemukan")
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, name string, email string) (*model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" || email == "" {
		return nil, ErrInvalidUser
	}

	_, err := s.repo.FindByEmail(ctx, email)

	if err == nil {
		return nil, ErrEmailExists
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	user := model.User{
		Name:  name,
		Email: email,
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.repo.FindByID(ctx, id)
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
