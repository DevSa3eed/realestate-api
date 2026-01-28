package repository

import (
	"context"
	"realestate-api/internal/domain/entities"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id int64) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByUsername(ctx context.Context, username string) (*entities.User, error)
	GetByPhone(ctx context.Context, phone string, countryCode string) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*entities.User, int64, error)
}

// PropertyRepository defines the interface for property data access
type PropertyRepository interface {
	Create(ctx context.Context, property *entities.Property) error
	GetByID(ctx context.Context, id int64) (*entities.Property, error)
	GetByRefNo(ctx context.Context, refNo string) (*entities.Property, error)
	Update(ctx context.Context, property *entities.Property) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, params PropertyListParams) ([]*entities.Property, int64, error)
	GetByCompanyID(ctx context.Context, companyID int64, limit, offset int) ([]*entities.Property, int64, error)
	GetByAgentID(ctx context.Context, agentID int64, limit, offset int) ([]*entities.Property, int64, error)
}

// PropertyListParams contains parameters for listing properties
type PropertyListParams struct {
	Limit        int
	Offset       int
	ListingType  string
	PropertyType string
	Category     string
	MinPrice     *float64
	MaxPrice     *float64
	Bedrooms     *int
	City         string
	Community    string
	CompanyID    *int64
	AgentID      *int64
	SortBy       string
	SortOrder    string
}

// LeadRepository defines the interface for lead data access
type LeadRepository interface {
	Create(ctx context.Context, lead *entities.Lead) error
	GetByID(ctx context.Context, id int64) (*entities.Lead, error)
	Update(ctx context.Context, lead *entities.Lead) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, params LeadListParams) ([]*entities.Lead, int64, error)
	GetByCompanyID(ctx context.Context, companyID int64, limit, offset int) ([]*entities.Lead, int64, error)
	GetByAgentID(ctx context.Context, agentID int64, limit, offset int) ([]*entities.Lead, int64, error)
	AddActivity(ctx context.Context, activity *entities.LeadActivity) error
	GetActivities(ctx context.Context, leadID int64) ([]*entities.LeadActivity, error)
}

// LeadListParams contains parameters for listing leads
type LeadListParams struct {
	Limit     int
	Offset    int
	Status    string
	Source    string
	CompanyID *int64
	AgentID   *int64
	FromDate  string
	ToDate    string
}

// CompanyRepository defines the interface for company data access
type CompanyRepository interface {
	Create(ctx context.Context, company *entities.Company) error
	GetByID(ctx context.Context, id int64) (*entities.Company, error)
	Update(ctx context.Context, company *entities.Company) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*entities.Company, int64, error)
}

// AgentRepository defines the interface for agent data access
type AgentRepository interface {
	Create(ctx context.Context, agent *entities.Agent) error
	GetByID(ctx context.Context, id int64) (*entities.Agent, error)
	GetByUserID(ctx context.Context, userID int64) (*entities.Agent, error)
	Update(ctx context.Context, agent *entities.Agent) error
	Delete(ctx context.Context, id int64) error
	GetByCompanyID(ctx context.Context, companyID int64, limit, offset int) ([]*entities.Agent, int64, error)
	GetTeamMembers(ctx context.Context, teamLeaderID int64) ([]*entities.Agent, error)
}
