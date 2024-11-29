package service

import (
	"context"
	"errors"
	"time"

	"github.com/s1lentmol/grpc-chat/internal/domain/entity"
	"github.com/s1lentmol/grpc-chat/internal/domain/repository"
	"github.com/s1lentmol/grpc-chat/internal/dto"
	"github.com/s1lentmol/grpc-chat/pkg/crypto"
	"github.com/s1lentmol/grpc-chat/pkg/validation"
)

var (
	ErrUserAlreadyExists  = errors.New("user with the provided user name already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserService interface {
	RegisterUser(context.Context, *dto.UserRegisterDTO) (*dto.UserDTO, error)
	LoginUser(context.Context, *dto.UserLoginDTO) (*dto.TokenDTO, error)
}

type UserServiceImpl struct {
	tokenService   UserTokenService
	userRepository repository.UserRepository
}

func NewUserService(tokenService UserTokenService, userRepository repository.UserRepository) *UserServiceImpl {
	return &UserServiceImpl{
		tokenService:   tokenService,
		userRepository: userRepository,
	}
}

func (us *UserServiceImpl) RegisterUser(ctx context.Context, userRegister *dto.UserRegisterDTO) (*dto.UserDTO, error) {
	if err := validation.ValidateUsername(userRegister.Username); err != nil {
		return nil, err
	}
	if err := validation.ValidatePassword(userRegister.Password); err != nil {
		return nil, err
	}

	user, err := us.userRepository.GetUserByUsername(ctx, userRegister.Username)
	if err != nil {
		return nil, err
	}
	if user != nil {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := crypto.HashPassword(userRegister.Password)
	if err != nil {
		return nil, err
	}

	newUser, err := us.userRepository.AddUser(ctx, &entity.User{
		CreatedAt: time.Now(),
		Username:  userRegister.Username,
		Password:  hashedPassword,
	})
	if err != nil {
		return nil, err
	}

	return &dto.UserDTO{
		ID:        int64(newUser.ID),
		CreatedAt: newUser.CreatedAt,
		Username:  newUser.Username,
		Role:      newUser.Role,
	}, nil
}

func (us *UserServiceImpl) LoginUser(ctx context.Context, userLogin *dto.UserLoginDTO) (*dto.TokenDTO, error) {
	user, err := us.userRepository.GetUserByUsername(ctx, userLogin.Username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := crypto.CheckPassword(userLogin.Password, user.Password); err != nil {
		if errors.Is(err, crypto.ErrInvalidCredentials) {
			return nil, ErrInvalidCredentials
		}

		return nil, err
	}

	token, err := us.tokenService.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.TokenDTO{
		Token: token,
	}, nil
}
