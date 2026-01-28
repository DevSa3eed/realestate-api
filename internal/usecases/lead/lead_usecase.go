package lead

import (
	"context"
	"errors"
	"realestate-api/internal/domain/dto"
	"realestate-api/internal/domain/entities"
	"realestate-api/internal/repository"
	"time"
)

// Common errors
var (
	ErrLeadNotFound = errors.New("lead not found")
)

// LeadUseCase defines the interface for lead business logic
type LeadUseCase interface {
	Create(ctx context.Context, companyID int64, req dto.CreateLeadRequest) (*dto.LeadResponse, error)
	GetByID(ctx context.Context, id int64) (*dto.LeadResponse, error)
	Update(ctx context.Context, id int64, req dto.UpdateLeadRequest) (*dto.LeadResponse, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, companyID int64, req dto.GetLeadsRequest) (*dto.PaginatedResponse[dto.LeadResponse], error)
	GetByAgent(ctx context.Context, agentID int64, page, pageSize int) (*dto.PaginatedResponse[dto.LeadResponse], error)
	AddActivity(ctx context.Context, userID int64, leadID int64, req dto.AddLeadActivityRequest) (*dto.LeadActivityResponse, error)
	GetActivities(ctx context.Context, leadID int64) ([]dto.LeadActivityResponse, error)
}

// leadUseCaseImpl implements LeadUseCase
type leadUseCaseImpl struct {
	repo repository.LeadRepository
}

// NewLeadUseCase creates a new lead use case
func NewLeadUseCase(repo repository.LeadRepository) LeadUseCase {
	return &leadUseCaseImpl{repo: repo}
}

// Create creates a new lead
func (uc *leadUseCaseImpl) Create(ctx context.Context, companyID int64, req dto.CreateLeadRequest) (*dto.LeadResponse, error) {
	lead := &entities.Lead{
		Name:        req.Name,
		Email:       req.Email,
		Phone:       req.Phone,
		CountryCode: req.CountryCode,
		Source:      req.Source,
		SubSource:   req.SubSource,
		Status:      "new",
		PropertyID:  req.PropertyID,
		CompanyID:   companyID,
		Notes:       req.Notes,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := uc.repo.Create(ctx, lead); err != nil {
		return nil, err
	}

	return toLeadResponse(lead), nil
}

// GetByID returns lead by ID
func (uc *leadUseCaseImpl) GetByID(ctx context.Context, id int64) (*dto.LeadResponse, error) {
	lead, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrLeadNotFound
	}
	return toLeadResponse(lead), nil
}

// Update updates a lead
func (uc *leadUseCaseImpl) Update(ctx context.Context, id int64, req dto.UpdateLeadRequest) (*dto.LeadResponse, error) {
	lead, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrLeadNotFound
	}

	// Apply updates
	if req.Status != nil {
		lead.Status = *req.Status
		// Track conversion
		if *req.Status == "converted" {
			now := time.Now()
			lead.ConvertedAt = &now
		}
	}
	if req.AgentID != nil {
		lead.AgentID = req.AgentID
	}
	if req.Notes != nil {
		lead.Notes = *req.Notes
	}

	lead.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, lead); err != nil {
		return nil, err
	}

	return toLeadResponse(lead), nil
}

// Delete deletes a lead
func (uc *leadUseCaseImpl) Delete(ctx context.Context, id int64) error {
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return ErrLeadNotFound
	}
	return uc.repo.Delete(ctx, id)
}

// List returns paginated list of leads
func (uc *leadUseCaseImpl) List(ctx context.Context, companyID int64, req dto.GetLeadsRequest) (*dto.PaginatedResponse[dto.LeadResponse], error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	params := repository.LeadListParams{
		Limit:     req.PageSize,
		Offset:    (req.Page - 1) * req.PageSize,
		Status:    req.Status,
		Source:    req.Source,
		CompanyID: &companyID,
		AgentID:   req.AgentID,
		FromDate:  req.FromDate,
		ToDate:    req.ToDate,
	}

	leads, total, err := uc.repo.List(ctx, params)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.LeadResponse, len(leads))
	for i, l := range leads {
		responses[i] = *toLeadResponse(l)
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse[dto.LeadResponse]{
		Data:       responses,
		TotalCount: total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetByAgent returns leads assigned to an agent
func (uc *leadUseCaseImpl) GetByAgent(ctx context.Context, agentID int64, page, pageSize int) (*dto.PaginatedResponse[dto.LeadResponse], error) {
	offset := (page - 1) * pageSize
	leads, total, err := uc.repo.GetByAgentID(ctx, agentID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.LeadResponse, len(leads))
	for i, l := range leads {
		responses[i] = *toLeadResponse(l)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.PaginatedResponse[dto.LeadResponse]{
		Data:       responses,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// AddActivity adds an activity to a lead
func (uc *leadUseCaseImpl) AddActivity(ctx context.Context, userID int64, leadID int64, req dto.AddLeadActivityRequest) (*dto.LeadActivityResponse, error) {
	// Verify lead exists
	_, err := uc.repo.GetByID(ctx, leadID)
	if err != nil {
		return nil, ErrLeadNotFound
	}

	activity := &entities.LeadActivity{
		LeadID:       leadID,
		ActivityType: req.ActivityType,
		Description:  req.Description,
		UserID:       userID,
		CreatedAt:    time.Now(),
	}

	if err := uc.repo.AddActivity(ctx, activity); err != nil {
		return nil, err
	}

	return &dto.LeadActivityResponse{
		ID:           activity.ID,
		ActivityType: activity.ActivityType,
		Description:  activity.Description,
		CreatedAt:    activity.CreatedAt,
	}, nil
}

// GetActivities returns all activities for a lead
func (uc *leadUseCaseImpl) GetActivities(ctx context.Context, leadID int64) ([]dto.LeadActivityResponse, error) {
	activities, err := uc.repo.GetActivities(ctx, leadID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.LeadActivityResponse, len(activities))
	for i, a := range activities {
		responses[i] = dto.LeadActivityResponse{
			ID:           a.ID,
			ActivityType: a.ActivityType,
			Description:  a.Description,
			CreatedAt:    a.CreatedAt,
		}
	}

	return responses, nil
}

func toLeadResponse(l *entities.Lead) *dto.LeadResponse {
	return &dto.LeadResponse{
		ID:          l.ID,
		Name:        l.Name,
		Email:       l.Email,
		Phone:       l.Phone,
		Source:      l.Source,
		SubSource:   l.SubSource,
		Status:      l.Status,
		PropertyID:  l.PropertyID,
		AgentID:     l.AgentID,
		Notes:       l.Notes,
		CreatedAt:   l.CreatedAt,
		ConvertedAt: l.ConvertedAt,
	}
}
