package user

import (
	"context"
	"errors"
	"realestate-api/internal/domain/dto"
	"realestate-api/internal/domain/entities"
	"realestate-api/internal/repository"
	"realestate-api/pkg/security"
	"strings"
)

// Common errors
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUsernameExists     = errors.New("username already exists")
	ErrPhoneExists        = errors.New("phone number already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
)

// UserUseCase defines the interface for user business logic
type UserUseCase interface {
	Register(ctx context.Context, req dto.RegisterUserRequest) (*dto.UserResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	GetProfile(ctx context.Context, userID int64) (*dto.UserResponse, error)
	UpdateProfile(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
	ChangePassword(ctx context.Context, userID int64, req dto.ChangePasswordRequest) error
	CheckEmail(ctx context.Context, email string) (bool, error)
	CheckUsername(ctx context.Context, username string) (bool, error)
	CheckPhone(ctx context.Context, phone string, countryCode int64) (bool, error)
}

// userUseCaseImpl implements UserUseCase
type userUseCaseImpl struct {
	repo       repository.UserRepository
	tokenMaker security.TokenMaker
	hasher     security.PasswordHasher
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(
	repo repository.UserRepository,
	tokenMaker security.TokenMaker,
	hasher security.PasswordHasher,
) UserUseCase {
	return &userUseCaseImpl{
		repo:       repo,
		tokenMaker: tokenMaker,
		hasher:     hasher,
	}
}

// Register creates a new user account
func (uc *userUseCaseImpl) Register(ctx context.Context, req dto.RegisterUserRequest) (*dto.UserResponse, error) {
	// Check if email already exists
	existingUser, _ := uc.repo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Check if username already exists
	existingUser, _ = uc.repo.GetByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, ErrUsernameExists
	}

	// Hash password
	hashedPassword, err := uc.hasher.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user entity
	user := &entities.User{
		Username:     req.Username,
		Email:        strings.ToLower(req.Email),
		PasswordHash: hashedPassword,
		PhoneNumber:  req.PhoneNumber,
		CountryCode:  req.CountryCode,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		UserTypeID:   req.UserTypeID,
		IsActive:     true,
		IsVerified:   false, // Require email verification
	}

	// Save to database
	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

// Login authenticates a user and returns tokens
func (uc *userUseCaseImpl) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	// Find user by email
	user, err := uc.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Verify password
	if !uc.hasher.Verify(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Generate tokens
	accessToken, err := uc.tokenMaker.CreateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.tokenMaker.CreateRefreshToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         *toUserResponse(user),
	}, nil
}

// GetProfile returns user profile
func (uc *userUseCaseImpl) GetProfile(ctx context.Context, userID int64) (*dto.UserResponse, error) {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return toUserResponse(user), nil
}

// UpdateProfile updates user profile
func (uc *userUseCaseImpl) UpdateProfile(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Apply updates
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.PhoneNumber != nil {
		user.PhoneNumber = *req.PhoneNumber
	}
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}

	if err := uc.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

// ChangePassword changes user password
func (uc *userUseCaseImpl) ChangePassword(ctx context.Context, userID int64, req dto.ChangePasswordRequest) error {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Verify old password
	if !uc.hasher.Verify(req.OldPassword, user.PasswordHash) {
		return errors.New("incorrect old password")
	}

	// Hash new password
	hashedPassword, err := uc.hasher.Hash(req.NewPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = hashedPassword
	return uc.repo.Update(ctx, user)
}

// CheckEmail checks if email exists
func (uc *userUseCaseImpl) CheckEmail(ctx context.Context, email string) (bool, error) {
	user, _ := uc.repo.GetByEmail(ctx, strings.ToLower(email))
	return user != nil, nil
}

// CheckUsername checks if username exists
func (uc *userUseCaseImpl) CheckUsername(ctx context.Context, username string) (bool, error) {
	user, _ := uc.repo.GetByUsername(ctx, username)
	return user != nil, nil
}

// CheckPhone checks if phone exists
func (uc *userUseCaseImpl) CheckPhone(ctx context.Context, phone string, countryCode int64) (bool, error) {
	user, _ := uc.repo.GetByPhone(ctx, phone, string(rune(countryCode)))
	return user != nil, nil
}

// Helper function to convert entity to response
func toUserResponse(user *entities.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Avatar:      user.Avatar,
		CompanyID:   user.CompanyID,
		IsVerified:  user.IsVerified,
	}
}
