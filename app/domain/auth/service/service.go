package service

import (
	"context"

	"github.com/akifkadioglu/starter/app/domain/auth/dto"
	"github.com/akifkadioglu/starter/app/domain/auth/repository"
)

type AuthService struct {
	repo *repository.AuthRepository
}

func NewService() *AuthService {
	return &AuthService{
		repo: repository.NewAuthRepository(),
	}
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (string, error) {

	return s.repo.Login(ctx, req)
}

func (s *AuthService) Register(context context.Context, req dto.RegisterRequest) (string, error) {

	return s.repo.Register(req)
}
