package dto

// RegisterUserRequest is the request body for user registration
type RegisterUserRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=50,alphanum"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	CountryCode string `json:"country_code" binding:"required"`
	FirstName   string `json:"first_name" binding:"required,min=2"`
	LastName    string `json:"last_name" binding:"required,min=2"`
	UserTypeID  int64  `json:"user_type_id" binding:"required"`
}

// LoginRequest is the request body for user login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse is the response for successful login
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

// UserResponse is the response for user data
type UserResponse struct {
	ID          int64   `json:"id"`
	Username    string  `json:"username"`
	Email       string  `json:"email"`
	PhoneNumber string  `json:"phone_number"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	Avatar      string  `json:"avatar"`
	UserType    string  `json:"user_type"`
	CompanyID   *int64  `json:"company_id,omitempty"`
	CompanyName *string `json:"company_name,omitempty"`
	IsVerified  bool    `json:"is_verified"`
}

// CheckEmailRequest is used to check if email exists
type CheckEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// CheckUsernameRequest is used to check if username exists
type CheckUsernameRequest struct {
	Username string `json:"username" binding:"required"`
}

// CheckPhoneRequest is used to check if phone exists
type CheckPhoneRequest struct {
	Phone       string `json:"phone" binding:"required"`
	CountryCode int64  `json:"country_code" binding:"required"`
}

// UpdateProfileRequest is the request for updating user profile
type UpdateProfileRequest struct {
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	Avatar      *string `json:"avatar,omitempty"`
}

// ChangePasswordRequest is the request for changing password
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// RefreshTokenRequest is the request for refreshing access token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
