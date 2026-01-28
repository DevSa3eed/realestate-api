package entities

import "time"

// User represents a system user
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never expose in JSON
	PhoneNumber  string    `json:"phone_number"`
	CountryCode  string    `json:"country_code"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Avatar       string    `json:"avatar"`
	UserTypeID   int64     `json:"user_type_id"`
	CompanyID    *int64    `json:"company_id,omitempty"`
	IsActive     bool      `json:"is_active"`
	IsVerified   bool      `json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

// UserType represents different types of users
type UserType struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`        // admin, agent, company_admin, customer
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

// Role represents a user role with permissions
type Role struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CompanyID   *int64 `json:"company_id,omitempty"` // nil = system role
	IsActive    bool   `json:"is_active"`
}

// Permission represents an action a user can perform
type Permission struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`        // create_property, edit_property, etc.
	Resource    string `json:"resource"`    // property, user, company, etc.
	Action      string `json:"action"`      // create, read, update, delete
	Description string `json:"description"`
}
