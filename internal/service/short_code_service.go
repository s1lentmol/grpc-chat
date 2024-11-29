package service

import "github.com/s1lentmol/grpc-chat/pkg/rand"

type ShortCodeService interface {
	GenerateShortCode(roomName string) string
}

type ShortCodeServiceImpl struct {
	shortCodeLength int
}

func NewShortCodeService(shortCodeLength int) ShortCodeService {
	return &ShortCodeServiceImpl{
		shortCodeLength: shortCodeLength,
	}
}

func (s *ShortCodeServiceImpl) GenerateShortCode(roomName string) string {
	return rand.Str(s.shortCodeLength)
}
