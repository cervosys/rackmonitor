package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"racktempmonitor/internal/model"
	"racktempmonitor/internal/repository"
	"racktempmonitor/pkg/crypto"
	"racktempmonitor/pkg/jwtutil"

	"github.com/google/uuid"
)

// AuthService defines the business-logic contract for authentication.
type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error)
	GetUserByID(ctx context.Context, id string) (*model.UserPublic, error)
	ListUsers(ctx context.Context) ([]model.UserPublic, error)
	CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.UserPublic, error)
	ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	exists, err := s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("auth service Register: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("%w: username already taken", ErrConflict)
	}

	exists, err = s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("auth service Register: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("%w: email already registered", ErrConflict)
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("auth service Register hash: %w", err)
	}

	now := time.Now().UTC()
	user := &model.User{
		ID:           "user_" + uuid.New().String(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         model.UserRoleUser,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("auth service Register create: %w", err)
	}

	token, err := jwtutil.Sign(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, fmt.Errorf("auth service Register sign: %w", err)
	}

	return &model.AuthResponse{Token: token, User: toPublic(user)}, nil
}

func (s *authService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	user, err := s.userRepo.FindByIdentifier(ctx, req.Identifier)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, fmt.Errorf("%w: invalid credentials", ErrUnauthorized)
		}
		return nil, fmt.Errorf("auth service Login find: %w", err)
	}

	if err := crypto.CheckPassword(req.Password, user.PasswordHash); err != nil {
		return nil, fmt.Errorf("%w: invalid credentials", ErrUnauthorized)
	}

	token, err := jwtutil.Sign(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, fmt.Errorf("auth service Login sign: %w", err)
	}

	return &model.AuthResponse{Token: token, User: toPublic(user)}, nil
}

func (s *authService) GetUserByID(ctx context.Context, id string) (*model.UserPublic, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	pub := toPublic(user)
	return &pub, nil
}

func (s *authService) ListUsers(ctx context.Context) ([]model.UserPublic, error) {
	users, err := s.userRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth service ListUsers: %w", err)
	}
	result := make([]model.UserPublic, len(users))
	for i, u := range users {
		result[i] = toPublic(&u)
	}
	return result, nil
}

func (s *authService) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.UserPublic, error) {
	exists, err := s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("auth service CreateUser: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("%w: username already taken", ErrConflict)
	}

	exists, err = s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("auth service CreateUser: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("%w: email already registered", ErrConflict)
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("auth service CreateUser hash: %w", err)
	}

	now := time.Now().UTC()
	user := &model.User{
		ID:           "user_" + uuid.New().String(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("auth service CreateUser create: %w", err)
	}

	pub := toPublic(user)
	return &pub, nil
}

func (s *authService) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("auth service ChangePassword find: %w", err)
	}

	if err := crypto.CheckPassword(currentPassword, user.PasswordHash); err != nil {
		return fmt.Errorf("%w: current password is incorrect", ErrUnauthorized)
	}

	hash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("auth service ChangePassword hash: %w", err)
	}

	user.PasswordHash = hash
	user.UpdatedAt = time.Now().UTC()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("auth service ChangePassword update: %w", err)
	}
	return nil
}

func toPublic(u *model.User) model.UserPublic {
	return model.UserPublic{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
	}
}
