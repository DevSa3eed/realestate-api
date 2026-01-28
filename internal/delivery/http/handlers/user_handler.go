package handlers

import (
	"net/http"
	"realestate-api/internal/delivery/http/middleware"
	"realestate-api/internal/domain/dto"
	"realestate-api/internal/usecases/user"
	"realestate-api/pkg/utils"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	useCase user.UserUseCase
}

// NewUserHandler creates a new user handler
func NewUserHandler(useCase user.UserUseCase) *UserHandler {
	return &UserHandler{useCase: useCase}
}

// RegisterPublicRoutes registers routes that don't require authentication
func (h *UserHandler) RegisterPublicRoutes(r *gin.RouterGroup) {
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	r.POST("/check-email", h.CheckEmail)
	r.POST("/check-username", h.CheckUsername)
	r.POST("/check-phone", h.CheckPhone)
}

// RegisterProtectedRoutes registers routes that require authentication
func (h *UserHandler) RegisterProtectedRoutes(r *gin.RouterGroup) {
	r.GET("/me", h.GetProfile)
	r.PUT("/profile", h.UpdateProfile)
	r.PUT("/password", h.ChangePassword)
}

// Register handles user registration
// @Summary Register a new user
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.RegisterUserRequest true "Registration details"
// @Success 201 {object} dto.UserResponse
// @Failure 400 {object} utils.APIError
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	result, err := h.useCase.Register(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse("User registered successfully", result))
}

// Login handles user login
// @Summary Login user
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 401 {object} utils.APIError
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	result, err := h.useCase.Login(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Login successful", result))
}

// GetProfile returns the authenticated user's profile
// @Summary Get user profile
// @Tags users
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} utils.APIError
// @Router /api/v1/users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	result, err := h.useCase.GetProfile(c.Request.Context(), payload.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Profile retrieved", result))
}

// UpdateProfile updates the authenticated user's profile
// @Summary Update user profile
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.UpdateProfileRequest true "Profile updates"
// @Success 200 {object} dto.UserResponse
// @Router /api/v1/users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	result, err := h.useCase.UpdateProfile(c.Request.Context(), payload.UserID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Profile updated", result))
}

// ChangePassword changes the user's password
// @Summary Change password
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.ChangePasswordRequest true "Password change"
// @Success 200 {object} utils.APIResponse
// @Router /api/v1/users/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	if err := h.useCase.ChangePassword(c.Request.Context(), payload.UserID, req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Password changed successfully", nil))
}

// CheckEmail checks if an email already exists
func (h *UserHandler) CheckEmail(c *gin.Context) {
	var req dto.CheckEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	exists, err := h.useCase.CheckEmail(c.Request.Context(), req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

// CheckUsername checks if a username already exists
func (h *UserHandler) CheckUsername(c *gin.Context) {
	var req dto.CheckUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	exists, err := h.useCase.CheckUsername(c.Request.Context(), req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

// CheckPhone checks if a phone number already exists
func (h *UserHandler) CheckPhone(c *gin.Context) {
	var req dto.CheckPhoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	exists, err := h.useCase.CheckPhone(c.Request.Context(), req.Phone, req.CountryCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{"exists": exists})
}
