package repository

import (
	"context"
	"strings"

	"github.com/akifkadioglu/starter/app/domain/auth/dto"
	"github.com/akifkadioglu/starter/app/infra/database"
	"github.com/akifkadioglu/starter/app/infra/entities"
	"github.com/akifkadioglu/starter/app/shared"
	"gorm.io/gorm"
)

type AuthRepository struct {
	DB *gorm.DB
}

func NewAuthRepository() *AuthRepository {
	db := database.GetDB()

	return &AuthRepository{
		DB: db,
	}
}

// Login authenticates a user with email and password
func (r *AuthRepository) Login(ctx context.Context, req dto.LoginRequest) (string, error) {
	var user entities.User
	err := r.DB.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", shared.NewError(gorm.ErrRecordNotFound, shared.T(ctx, "auth.login.error.not_found"))
		}
		return "", shared.NewError(gorm.ErrRecordNotFound, shared.T(ctx, "shared.error.something_went_wrong"))
	}

	if !shared.CheckPasswordHash(req.Password, user.Password) {
		return "", shared.NewError(gorm.ErrRecordNotFound, shared.T(ctx, "auth.login.error.invalid_password"))
	}
	userID := user.ID.String()
	JWTClaim := shared.JWTClaim{
		UserID: userID,
	}

	token, err := shared.GenerateToken(JWTClaim, shared.TokenUser)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (r *AuthRepository) Register(req dto.RegisterRequest) (string, error) {
	var user entities.User
	user.Email = strings.ToLower(req.Email)
	user.Password = shared.HashPassword(req.Password)
	user.Name = req.Name
	user.CitizenID = req.CitizenID
	err := r.DB.Create(&user).Error
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			return "", shared.NewError(gorm.ErrRecordNotFound, shared.T(context.Background(), "auth.register.error.email_exists"))
		}
		return "", shared.NewError(err, shared.T(context.Background(), "shared.error.something_went_wrong"))
	}
	userID := user.ID.String()
	JWTClaim := shared.JWTClaim{
		UserID: userID,
	}

	token, err := shared.GenerateToken(JWTClaim, shared.TokenUser)
	if err != nil {
		return "", err
	}
	return token, nil
}
