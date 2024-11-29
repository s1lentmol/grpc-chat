package service

import (
	"errors"
	"fmt"
	"time"

	token "github.com/s1lentmol/grpc-chat/pkg/token/usertoken"
)

var ErrInvalidUserToken = errors.New("invalid token")

type UserTokenService interface {
	GenerateToken(int, string, string) (string, error)
	ValidateToken(string) error
	GetUserIDFromToken(string) (int, error)
	GetUserNameFromToken(string) (string, error)
	GetUserRoleFromToken(string) (string, error)
}

type UserTokenServiceImpl struct {
	secret   string
	duration time.Duration
}

func NewUserTokenService(secret string, duration time.Duration) *UserTokenServiceImpl {
	return &UserTokenServiceImpl{
		secret:   secret,
		duration: duration,
	}
}

func (s *UserTokenServiceImpl) GenerateToken(userID int, userName, userRole string) (string, error) {
	token, err := token.Generate(userID, userName, userRole, s.duration, s.secret)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}

func (s *UserTokenServiceImpl) ValidateToken(t string) error {
	if err := token.Validate(t, s.secret); err != nil {
		return ErrInvalidChatToken
	}
	return nil
}

func (s *UserTokenServiceImpl) GetUserIDFromToken(t string) (int, error) {
	userID, err := token.GetClaim[float64](t, s.secret, token.ClaimUserIDKey)
	if err != nil {
		return 0, ErrInvalidChatToken
	}
	return int(userID), nil
}

func (s *UserTokenServiceImpl) GetUserNameFromToken(t string) (string, error) {
	userName, err := token.GetClaim[string](t, s.secret, token.ClaimUserNameKey)
	if err != nil {
		return "", ErrInvalidChatToken
	}
	return userName, nil
}

func (s *UserTokenServiceImpl) GetUserRoleFromToken(t string) (string, error) {
	userRole, err := token.GetClaim[string](t, s.secret, token.ClaimUserRoleKey)
	if err != nil {
		return "", ErrInvalidChatToken
	}
	return userRole, nil
}
