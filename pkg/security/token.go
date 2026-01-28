package security

import (
	"errors"
	"time"

	"github.com/o1egl/paseto"
)

var (
	ErrInvalidToken = errors.New("token is invalid")
	ErrExpiredToken = errors.New("token has expired")
)

// TokenPayload contains the payload data of the token
type TokenPayload struct {
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	CompanyID int64     `json:"company_id"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Valid checks if the token payload is valid
func (p *TokenPayload) Valid() error {
	if time.Now().After(p.ExpiresAt) {
		return ErrExpiredToken
	}
	return nil
}

// TokenMaker is an interface for managing tokens
type TokenMaker interface {
	CreateAccessToken(userID int64, email string) (string, error)
	CreateRefreshToken(userID int64, email string) (string, error)
	VerifyToken(token string) (*TokenPayload, error)
}

// PasetoMaker implements TokenMaker using PASETO
type PasetoMaker struct {
	paseto       *paseto.V2
	symmetricKey []byte
	accessTTL    time.Duration
	refreshTTL   time.Duration
}

// NewPasetoMaker creates a new PasetoMaker
func NewPasetoMaker(symmetricKey string, accessTTLMinutes, refreshTTLHours int) (TokenMaker, error) {
	if len(symmetricKey) < 32 {
		return nil, errors.New("symmetric key must be at least 32 characters")
	}

	return &PasetoMaker{
		paseto:       paseto.NewV2(),
		symmetricKey: []byte(symmetricKey)[:32],
		accessTTL:    time.Duration(accessTTLMinutes) * time.Minute,
		refreshTTL:   time.Duration(refreshTTLHours) * time.Hour,
	}, nil
}

// CreateAccessToken creates a new access token
func (m *PasetoMaker) CreateAccessToken(userID int64, email string) (string, error) {
	payload := &TokenPayload{
		UserID:    userID,
		Email:     email,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(m.accessTTL),
	}

	return m.paseto.Encrypt(m.symmetricKey, payload, nil)
}

// CreateRefreshToken creates a new refresh token
func (m *PasetoMaker) CreateRefreshToken(userID int64, email string) (string, error) {
	payload := &TokenPayload{
		UserID:    userID,
		Email:     email,
		IssuedAt:  time.Now(),
		ExpiresAt: time.Now().Add(m.refreshTTL),
	}

	return m.paseto.Encrypt(m.symmetricKey, payload, nil)
}

// VerifyToken verifies and parses a token
func (m *PasetoMaker) VerifyToken(token string) (*TokenPayload, error) {
	payload := &TokenPayload{}

	err := m.paseto.Decrypt(token, m.symmetricKey, payload, nil)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if err := payload.Valid(); err != nil {
		return nil, err
	}

	return payload, nil
}
