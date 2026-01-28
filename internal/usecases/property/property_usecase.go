package property

import (
	"context"
	"errors"
	"fmt"
	"realestate-api/internal/domain/dto"
	"realestate-api/internal/domain/entities"
	"realestate-api/internal/repository"
	"time"
)

// Common errors
var (
	ErrPropertyNotFound = errors.New("property not found")
	ErrUnauthorized     = errors.New("unauthorized to perform this action")
)

// PropertyUseCase defines the interface for property business logic
type PropertyUseCase interface {
	Create(ctx context.Context, userID int64, companyID int64, req dto.CreatePropertyRequest) (*dto.PropertyResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.PropertyResponse, error)
	GetByRefNo(ctx context.Context, refNo string) (*dto.PropertyResponse, error)
	Update(ctx context.Context, userID int64, id int64, req dto.UpdatePropertyRequest) (*dto.PropertyResponse, error)
	Delete(ctx context.Context, userID int64, id int64) error
	List(ctx context.Context, req dto.GetPropertiesRequest) (*dto.PaginatedResponse[dto.PropertyResponse], error)
	GetByCompany(ctx context.Context, companyID int64, page, pageSize int) (*dto.PaginatedResponse[dto.PropertyResponse], error)
	GetByAgent(ctx context.Context, agentID int64, page, pageSize int) (*dto.PaginatedResponse[dto.PropertyResponse], error)
}

// propertyUseCaseImpl implements PropertyUseCase
type propertyUseCaseImpl struct {
	repo      repository.PropertyRepository
	agentRepo repository.AgentRepository
}

// NewPropertyUseCase creates a new property use case
func NewPropertyUseCase(
	repo repository.PropertyRepository,
	agentRepo repository.AgentRepository,
) PropertyUseCase {
	return &propertyUseCaseImpl{
		repo:      repo,
		agentRepo: agentRepo,
	}
}

// Create creates a new property
func (uc *propertyUseCaseImpl) Create(ctx context.Context, userID int64, companyID int64, req dto.CreatePropertyRequest) (*dto.PropertyResponse, error) {
	// Generate reference number
	refNo := generateRefNo(companyID)

	// Get agent ID from user ID
	agent, err := uc.agentRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("agent not found for user")
	}

	property := &entities.Property{
		RefNo:         refNo,
		Title:         req.Title,
		TitleAr:       req.TitleAr,
		Description:   req.Description,
		DescriptionAr: req.DescriptionAr,
		PropertyType:  req.PropertyType,
		Category:      req.Category,
		ListingType:   req.ListingType,
		Status:        "active",
		Price:         req.Price,
		Currency:      req.Currency,
		Bedrooms:      req.Bedrooms,
		Bathrooms:     req.Bathrooms,
		BuiltUpArea:   req.BuiltUpArea,
		PlotArea:      req.PlotArea,
		UnitOfMeasure: req.UnitOfMeasure,
		Furnished:     req.Furnished,
		Parking:       req.Parking,
		CompanyID:     companyID,
		AgentID:       agent.ID,
		IsVerified:    false,
		IsExclusive:   false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := uc.repo.Create(ctx, property); err != nil {
		return nil, err
	}

	return toPropertyResponse(property), nil
}

// GetByID returns property by ID
func (uc *propertyUseCaseImpl) GetByID(ctx context.Context, id int64) (*dto.PropertyResponse, error) {
	property, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrPropertyNotFound
	}
	return toPropertyResponse(property), nil
}

// GetByRefNo returns property by reference number
func (uc *propertyUseCaseImpl) GetByRefNo(ctx context.Context, refNo string) (*dto.PropertyResponse, error) {
	property, err := uc.repo.GetByRefNo(ctx, refNo)
	if err != nil {
		return nil, ErrPropertyNotFound
	}
	return toPropertyResponse(property), nil
}

// Update updates a property
func (uc *propertyUseCaseImpl) Update(ctx context.Context, userID int64, id int64, req dto.UpdatePropertyRequest) (*dto.PropertyResponse, error) {
	property, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrPropertyNotFound
	}

	// Apply updates
	if req.Title != nil {
		property.Title = *req.Title
	}
	if req.TitleAr != nil {
		property.TitleAr = *req.TitleAr
	}
	if req.Description != nil {
		property.Description = *req.Description
	}
	if req.Price != nil {
		property.Price = *req.Price
	}
	if req.Status != nil {
		property.Status = *req.Status
	}
	if req.IsVerified != nil {
		property.IsVerified = *req.IsVerified
	}
	if req.IsExclusive != nil {
		property.IsExclusive = *req.IsExclusive
	}

	property.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, property); err != nil {
		return nil, err
	}

	return toPropertyResponse(property), nil
}

// Delete deletes a property
func (uc *propertyUseCaseImpl) Delete(ctx context.Context, userID int64, id int64) error {
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return ErrPropertyNotFound
	}

	return uc.repo.Delete(ctx, id)
}

// List returns paginated list of properties
func (uc *propertyUseCaseImpl) List(ctx context.Context, req dto.GetPropertiesRequest) (*dto.PaginatedResponse[dto.PropertyResponse], error) {
	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	params := repository.PropertyListParams{
		Limit:        req.PageSize,
		Offset:       (req.Page - 1) * req.PageSize,
		ListingType:  req.ListingType,
		PropertyType: req.PropertyType,
		Category:     req.Category,
		MinPrice:     req.MinPrice,
		MaxPrice:     req.MaxPrice,
		Bedrooms:     req.Bedrooms,
		City:         req.City,
		Community:    req.Community,
		SortBy:       req.SortBy,
		SortOrder:    req.SortOrder,
	}

	properties, total, err := uc.repo.List(ctx, params)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.PropertyResponse, len(properties))
	for i, p := range properties {
		responses[i] = *toPropertyResponse(p)
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse[dto.PropertyResponse]{
		Data:       responses,
		TotalCount: total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetByCompany returns properties by company
func (uc *propertyUseCaseImpl) GetByCompany(ctx context.Context, companyID int64, page, pageSize int) (*dto.PaginatedResponse[dto.PropertyResponse], error) {
	offset := (page - 1) * pageSize
	properties, total, err := uc.repo.GetByCompanyID(ctx, companyID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.PropertyResponse, len(properties))
	for i, p := range properties {
		responses[i] = *toPropertyResponse(p)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse[dto.PropertyResponse]{
		Data:       responses,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetByAgent returns properties by agent
func (uc *propertyUseCaseImpl) GetByAgent(ctx context.Context, agentID int64, page, pageSize int) (*dto.PaginatedResponse[dto.PropertyResponse], error) {
	offset := (page - 1) * pageSize
	properties, total, err := uc.repo.GetByAgentID(ctx, agentID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.PropertyResponse, len(properties))
	for i, p := range properties {
		responses[i] = *toPropertyResponse(p)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse[dto.PropertyResponse]{
		Data:       responses,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// Helper functions
func generateRefNo(companyID int64) string {
	return fmt.Sprintf("PROP-%d-%d", companyID, time.Now().UnixNano()%100000)
}

func toPropertyResponse(p *entities.Property) *dto.PropertyResponse {
	return &dto.PropertyResponse{
		ID:           p.ID,
		RefNo:        p.RefNo,
		Title:        p.Title,
		TitleAr:      p.TitleAr,
		Description:  p.Description,
		PropertyType: p.PropertyType,
		Category:     p.Category,
		ListingType:  p.ListingType,
		Status:       p.Status,
		Price:        p.Price,
		Currency:     p.Currency,
		Bedrooms:     p.Bedrooms,
		Bathrooms:    p.Bathrooms,
		BuiltUpArea:  p.BuiltUpArea,
		PlotArea:     p.PlotArea,
		Furnished:    p.Furnished,
		Parking:      p.Parking,
		IsVerified:   p.IsVerified,
		IsExclusive:  p.IsExclusive,
	}
}
