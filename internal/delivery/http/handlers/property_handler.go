package handlers

import (
	"net/http"
	"realestate-api/internal/delivery/http/middleware"
	"realestate-api/internal/domain/dto"
	"realestate-api/internal/usecases/property"
	"realestate-api/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PropertyHandler handles property-related HTTP requests
type PropertyHandler struct {
	useCase property.PropertyUseCase
}

// NewPropertyHandler creates a new property handler
func NewPropertyHandler(useCase property.PropertyUseCase) *PropertyHandler {
	return &PropertyHandler{useCase: useCase}
}

// RegisterPublicRoutes registers routes that don't require authentication
func (h *PropertyHandler) RegisterPublicRoutes(r *gin.RouterGroup) {
	r.GET("", h.List)
	r.GET("/:id", h.GetByID)
	r.GET("/ref/:refNo", h.GetByRefNo)
}

// RegisterProtectedRoutes registers routes that require authentication
func (h *PropertyHandler) RegisterProtectedRoutes(r *gin.RouterGroup) {
	r.POST("", h.Create)
	r.PUT("/:id", h.Update)
	r.DELETE("/:id", h.Delete)
	r.GET("/company/:companyId", h.GetByCompany)
	r.GET("/agent/:agentId", h.GetByAgent)
}

// Create creates a new property
// @Summary Create a new property
// @Tags properties
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreatePropertyRequest true "Property details"
// @Success 201 {object} dto.PropertyResponse
// @Router /api/v1/properties [post]
func (h *PropertyHandler) Create(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	var req dto.CreatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	// Get company ID from payload (assuming it's stored there)
	companyID := payload.CompanyID

	result, err := h.useCase.Create(c.Request.Context(), payload.UserID, companyID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse("Property created successfully", result))
}

// GetByID returns a property by ID
// @Summary Get property by ID
// @Tags properties
// @Produce json
// @Param id path int true "Property ID"
// @Success 200 {object} dto.PropertyResponse
// @Router /api/v1/properties/{id} [get]
func (h *PropertyHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	result, err := h.useCase.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Property retrieved", result))
}

// GetByRefNo returns a property by reference number
// @Summary Get property by reference number
// @Tags properties
// @Produce json
// @Param refNo path string true "Reference Number"
// @Success 200 {object} dto.PropertyResponse
// @Router /api/v1/properties/ref/{refNo} [get]
func (h *PropertyHandler) GetByRefNo(c *gin.Context) {
	refNo := c.Param("refNo")

	result, err := h.useCase.GetByRefNo(c.Request.Context(), refNo)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Property retrieved", result))
}

// Update updates a property
// @Summary Update a property
// @Tags properties
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Property ID"
// @Param request body dto.UpdatePropertyRequest true "Property updates"
// @Success 200 {object} dto.PropertyResponse
// @Router /api/v1/properties/{id} [put]
func (h *PropertyHandler) Update(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	var req dto.UpdatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	result, err := h.useCase.Update(c.Request.Context(), payload.UserID, id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Property updated", result))
}

// Delete deletes a property
// @Summary Delete a property
// @Tags properties
// @Security BearerAuth
// @Param id path int true "Property ID"
// @Success 200 {object} utils.APIResponse
// @Router /api/v1/properties/{id} [delete]
func (h *PropertyHandler) Delete(c *gin.Context) {
	payload, err := middleware.GetAuthPayload(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.ErrorResponse(err))
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	if err := h.useCase.Delete(c.Request.Context(), payload.UserID, id); err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Property deleted", nil))
}

// List returns a paginated list of properties
// @Summary List properties
// @Tags properties
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param listing_type query string false "Listing type (sale/rent)"
// @Param property_type query string false "Property type"
// @Param category query string false "Category"
// @Success 200 {object} dto.PaginatedResponse[dto.PropertyResponse]
// @Router /api/v1/properties [get]
func (h *PropertyHandler) List(c *gin.Context) {
	var req dto.GetPropertiesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.ValidationError(err))
		return
	}

	// Set defaults
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	result, err := h.useCase.List(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetByCompany returns properties by company
func (h *PropertyHandler) GetByCompany(c *gin.Context) {
	companyID, err := strconv.ParseInt(c.Param("companyId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.useCase.GetByCompany(c.Request.Context(), companyID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetByAgent returns properties by agent
func (h *PropertyHandler) GetByAgent(c *gin.Context) {
	agentID, err := strconv.ParseInt(c.Param("agentId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse(err))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, err := h.useCase.GetByAgent(c.Request.Context(), agentID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse(err))
		return
	}

	c.JSON(http.StatusOK, result)
}
