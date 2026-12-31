package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"encoding/json"
	"sentinel-api/internal/cache"
	_ "sentinel-api/internal/cache"
	"sentinel-api/internal/model"
	"sentinel-api/internal/repository"

	"golang.org/x/sync/singleflight"
)

var (
	ErrInvalidUser  = errors.New("data pengguna tidak valid")
	ErrEmailExists  = errors.New("email sudah digunakan")
	ErrUserNotFound = errors.New("pengguna tidak ditemukan")
)

type UserCache interface {
	Get(ctx context.Context, key string) (string, error)

	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error

	Delete(ctx context.Context, key string) error
}

type UserService struct {
	repo      *repository.UserRepository
	cache     UserCache
	userGroup singleflight.Group
}

func NewUserService(repo *repository.UserRepository, cache UserCache) *UserService {
	return &UserService{repo: repo, cache: cache}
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

func (s *UserService) GetUserByID(
	ctx context.Context,
	id int64,
) (*model.User, error) {
	cacheKey := fmt.Sprintf("user:%d", id)

	cachedData, err := s.cache.Get(ctx, cacheKey)

	if err == nil {
		var user model.User

		if err := json.Unmarshal(
			[]byte(cachedData),
			&user,
		); err == nil {
			return &user, nil
		}

		_ = s.cache.Delete(ctx, cacheKey)
	} else if !errors.Is(err, cache.ErrCacheMiss) {
		log.Printf("Redis gagal membaca cache: %v", err)
	}

	result, err, _ := s.userGroup.Do(
		cacheKey,
		func() (interface{}, error) {
			cachedData, err := s.cache.Get(ctx, cacheKey)

			if err == nil {
				var user model.User

				if err := json.Unmarshal(
					[]byte(cachedData),
					&user,
				); err == nil {
					return &user, nil
				}

				_ = s.cache.Delete(ctx, cacheKey)
			}

			user, err := s.repo.FindByID(ctx, id)
			if err != nil {
				return nil, err
			}

			jsonData, err := json.Marshal(user)
			if err != nil {
				return user, nil
			}

			if err := s.cache.Set(
				ctx,
				cacheKey,
				jsonData,
				5*time.Minute,
			); err != nil {
				log.Printf("Gagal menyimpan cache: %v", err)
			}

			return user, nil
		},
	)

	if err != nil {
		return nil, err
	}

	user, ok := result.(*model.User)
	if !ok {
		return nil, fmt.Errorf("hasil pengambilan user tidak valid")
	}

	return user, nil
}

func (s *UserService) invalidUserCache(ctx context.Context, id int64) {
	cacheKey := fmt.Sprintf("user:%d", id)

	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		log.Printf("Gagal menghapus cache user ID %d: %v", id, err)
	}
}
