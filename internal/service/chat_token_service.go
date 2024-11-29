package service

import (
	"errors"
	"fmt"

	token "github.com/s1lentmol/grpc-chat/pkg/token/chattoken"
)

var ErrInvalidChatToken = errors.New("invalid token")

type ChatTokenService interface {
	GenerateToken(username, shortCode string) (string, error)
	ValidateToken(token string) error
	GetUserNameFromToken(token string) (string, error)
	GetShortCodeFromToken(token string) (string, error)
}

type ChatTokenServiceImpl struct {
	secret string
}

func NewChatTokenService(secret string) *ChatTokenServiceImpl {
	return &ChatTokenServiceImpl{
		secret: secret,
	}
}

func (s *ChatTokenServiceImpl) GenerateToken(username, shortCode string) (string, error) {
	token, err := token.Generate(username, shortCode, s.secret)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}

func (s *ChatTokenServiceImpl) ValidateToken(t string) error {
	if err := token.Validate(t, s.secret); err != nil {
		return ErrInvalidChatToken
	}
	return nil
}

func (s *ChatTokenServiceImpl) GetUserNameFromToken(t string) (string, error) {
	userName, err := token.GetClaim(t, s.secret, token.ClaimUserNameKey)
	if err != nil {
		return "", ErrInvalidChatToken
	}
	return userName, nil
}

func (s *ChatTokenServiceImpl) GetShortCodeFromToken(t string) (string, error) {
	shortCode, err := token.GetClaim(t, s.secret, token.ClaimShortCodeKey)
	if err != nil {
		return "", ErrInvalidChatToken
	}
	return shortCode, nil
}
