package usecase

import (
	"context"
	"errors"
	"time"

	"go-api/cache"
	"go-api/model"
	"go-api/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	ListUsers() ([]model.User, error)
	GetUserByID(id uint) (model.User, error)
	CreateUser(user *model.User) error
	VerifyPassword(user *model.User, password string) error
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
	return &userUsecase{repo}
}

func (u *userUsecase) ListUsers() ([]model.User, error) {
	ctx := context.Background()
	cacheKey := cache.UsersKey()

	// Tentar buscar do cache primeiro
	var users []model.User
	err := cache.Cache.Get(ctx, cacheKey, &users)
	if err == nil {
		return users, nil
	}

	// Se não estiver no cache, buscar do banco
	users, err = u.repo.GetAll()
	if err != nil {
		return nil, err
	}

	// Armazenar no cache por 5 minutos
	cache.Cache.Set(ctx, cacheKey, users, 5*time.Minute)

	return users, nil
}

func (u *userUsecase) GetUserByID(id uint) (model.User, error) {
	if id == 0 {
		return model.User{}, errors.New("invalid user ID")
	}

	ctx := context.Background()
	cacheKey := cache.UserKey(id)

	// Tentar buscar do cache primeiro
	var user model.User
	err := cache.Cache.Get(ctx, cacheKey, &user)
	if err == nil {
		return user, nil
	}

	// Se não estiver no cache, buscar do banco
	user, err = u.repo.GetByID(id)
	if err != nil {
		return model.User{}, err
	}

	// Armazenar no cache por 10 minutos
	cache.Cache.Set(ctx, cacheKey, user, 10*time.Minute)

	return user, nil
}

func (u *userUsecase) CreateUser(user *model.User) error {
	// Validações de regra de negócio
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}
	if user.Password == "" {
		return errors.New("password is required")
	}
	if len(user.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}

	// Hash da senha antes de salvar
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	user.Password = string(hashedPassword)

	err = u.repo.Create(user)
	if err != nil {
		return err
	}

	// Invalidar cache de usuários após criar
	ctx := context.Background()
	cache.Cache.Delete(ctx, cache.UsersKey())

	return nil
}

func (u *userUsecase) VerifyPassword(user *model.User, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}
