package services

import (
	"context"
	"errors"
	"finalProject/internal/config"
	"finalProject/internal/database"
	"finalProject/internal/models"
	"finalProject/internal/repository"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (AuthResult, error)
	Login(ctx context.Context, email, password string) (AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (AuthTokens, error)
	ParseToken(tokenString string) (*tokenClaims, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthResult struct {
	User   models.User `json:"user"`
	Tokens AuthTokens  `json:"tokens"`
}

type tokenClaims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

func (s *authService) Register(ctx context.Context, name, email, password string) (AuthResult, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(strings.ToLower(email))
	if name == "" || email == "" || password == "" {
		return AuthResult{}, errors.New("name, email and password are required")
	}
	if len(password) < 6 {
		return AuthResult{}, errors.New("password must be at least 6 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.userRepo.Create(ctx, models.User{Name: name, Email: email, PasswordHash: string(hash)})
	if err != nil {
		return AuthResult{}, err
	}

	tokens, err := s.createTokenPair(ctx, user)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Tokens: tokens}, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (AuthResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, errors.New("invalid email or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return AuthResult{}, errors.New("invalid email or password")
	}

	tokens, err := s.createTokenPair(ctx, user)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{User: user, Tokens: tokens}, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (AuthTokens, error) {
	claims, err := s.ParseToken(refreshToken)
	if err != nil {
		return AuthTokens{}, err
	}
	if claims.Type != "refresh" {
		return AuthTokens{}, errors.New("invalid token type")
	}

	key := refreshKey(claims.UserID)
	if database.Redis != nil {
		stored, err := database.Redis.Get(ctx, key).Result()
		if err != nil || stored != refreshToken {
			return AuthTokens{}, errors.New("refresh token is expired or revoked")
		}
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return AuthTokens{}, err
	}
	return s.createTokenPair(ctx, user)
}

func (s *authService) ParseToken(tokenString string) (*tokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.App.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*tokenClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (s *authService) createTokenPair(ctx context.Context, user models.User) (AuthTokens, error) {
	access, err := signToken(user, "access", config.App.AccessTokenTTL)
	if err != nil {
		return AuthTokens{}, err
	}
	refresh, err := signToken(user, "refresh", config.App.RefreshTokenTTL)
	if err != nil {
		return AuthTokens{}, err
	}

	if database.Redis != nil {
		_ = database.Redis.Set(ctx, refreshKey(user.ID), refresh, config.App.RefreshTokenTTL).Err()
	}

	return AuthTokens{AccessToken: access, RefreshToken: refresh}, nil
}

func signToken(user models.User, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := tokenClaims{
		UserID: user.ID,
		Email:  user.Email,
		Type:   tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   fmt.Sprint(user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(config.App.JWTSecret))
}

func refreshKey(userID int) string {
	return fmt.Sprintf("refresh:%d", userID)
}
