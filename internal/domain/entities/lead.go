package entities

import "time"

// Lead represents a potential customer inquiry
type Lead struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone"`
	CountryCode string     `json:"country_code"`
	Source      string     `json:"source"`      // website, mobile_app, walkin, referral
	SubSource   string     `json:"sub_source"`  // specific campaign or page
	Status      string     `json:"status"`      // new, contacted, qualified, converted, lost
	PropertyID  *int64     `json:"property_id,omitempty"`
	AgentID     *int64     `json:"agent_id,omitempty"`
	CompanyID   int64      `json:"company_id"`
	Notes       string     `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ConvertedAt *time.Time `json:"converted_at,omitempty"`
}

// LeadActivity tracks interactions with a lead
type LeadActivity struct {
	ID           int64     `json:"id"`
	LeadID       int64     `json:"lead_id"`
	ActivityType string    `json:"activity_type"` // call, email, meeting, note
	Description  string    `json:"description"`
	UserID       int64     `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
}
