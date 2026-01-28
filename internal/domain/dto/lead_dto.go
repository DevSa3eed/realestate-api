package dto

import "time"

// CreateLeadRequest is the request body for creating a lead
type CreateLeadRequest struct {
	Name        string `json:"name" binding:"required,min=2"`
	Email       string `json:"email" binding:"required,email"`
	Phone       string `json:"phone" binding:"required"`
	CountryCode string `json:"country_code" binding:"required"`
	Source      string `json:"source" binding:"required,oneof=website mobile_app walkin referral social_media"`
	SubSource   string `json:"sub_source"`
	PropertyID  *int64 `json:"property_id,omitempty"`
	Notes       string `json:"notes"`
}

// UpdateLeadRequest is the request body for updating a lead
type UpdateLeadRequest struct {
	Status  *string `json:"status,omitempty" binding:"omitempty,oneof=new contacted qualified converted lost"`
	AgentID *int64  `json:"agent_id,omitempty"`
	Notes   *string `json:"notes,omitempty"`
}

// LeadResponse is the response for lead data
type LeadResponse struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	Source      string     `json:"source"`
	SubSource   string     `json:"sub_source"`
	Status      string     `json:"status"`
	PropertyID  *int64     `json:"property_id,omitempty"`
	AgentID     *int64     `json:"agent_id,omitempty"`
	AgentName   *string    `json:"agent_name,omitempty"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	ConvertedAt *time.Time `json:"converted_at,omitempty"`
}

// GetLeadsRequest is the request for listing leads with filters
type GetLeadsRequest struct {
	Page     int    `form:"page" binding:"gte=1"`
	PageSize int    `form:"page_size" binding:"gte=1,lte=100"`
	Status   string `form:"status"`
	Source   string `form:"source"`
	AgentID  *int64 `form:"agent_id"`
	FromDate string `form:"from_date"`
	ToDate   string `form:"to_date"`
}

// AddLeadActivityRequest is the request for adding activity to a lead
type AddLeadActivityRequest struct {
	ActivityType string `json:"activity_type" binding:"required,oneof=call email meeting note"`
	Description  string `json:"description" binding:"required"`
}

// LeadActivityResponse is the response for lead activity
type LeadActivityResponse struct {
	ID           int64     `json:"id"`
	ActivityType string    `json:"activity_type"`
	Description  string    `json:"description"`
	UserName     string    `json:"user_name"`
	CreatedAt    time.Time `json:"created_at"`
}
