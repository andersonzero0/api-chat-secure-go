package service

import (
	"andersonzero0/api-chat-secure/internal/model"
	"andersonzero0/api-chat-secure/internal/repository"
	"context"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	CreateUser(ctx context.Context, username, password string, publicKey string) (string, error)
	GetUser(ctx context.Context, id string) (*model.User, error)
	Login(ctx context.Context, username, password string) (*model.User, error)
}

type userService struct {
	repo repository.UserRepo
}

func NewUserService(r repository.UserRepo) UserService {
	return &userService{repo: r}
}

func (s *userService) CreateUser(ctx context.Context, username, password string, publicKey string) (string, error) {
	if username == "" || password == "" || publicKey == "" {
		return "", errors.New("missing fields")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	u := &model.User{
		Username:  username,
		Password:  string(hashed),
		PublicKey: publicKey,
	}
	return s.repo.Create(ctx, u)
}

func (s *userService) GetUser(ctx context.Context, id string) (*model.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *userService) Login(ctx context.Context, username, password string) (*model.User, error) {
	if username == "" || password == "" {
		return nil, errors.New("missing username or password")
	}

	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}
