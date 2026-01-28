package entities

import "time"

// Company represents a real estate company/agency
type Company struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	NameAr       string    `json:"name_ar"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	Website      string    `json:"website"`
	Logo         string    `json:"logo"`
	LicenseNo    string    `json:"license_no"`
	Country      string    `json:"country"`
	City         string    `json:"city"`
	Address      string    `json:"address"`
	Description  string    `json:"description"`
	IsVerified   bool      `json:"is_verified"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Department represents a department within a company
type Department struct {
	ID          int64  `json:"id"`
	CompanyID   int64  `json:"company_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ManagerID   *int64 `json:"manager_id,omitempty"`
	IsActive    bool   `json:"is_active"`
}

// Agent represents a real estate agent
type Agent struct {
	ID            int64   `json:"id"`
	UserID        int64   `json:"user_id"`
	CompanyID     int64   `json:"company_id"`
	DepartmentID  *int64  `json:"department_id,omitempty"`
	RefNo         string  `json:"ref_no"`
	BRN           string  `json:"brn"` // Broker Registration Number
	Specialization string `json:"specialization"`
	Languages     string  `json:"languages"`
	Bio           string  `json:"bio"`
	IsTeamLeader  bool    `json:"is_team_leader"`
	TeamLeaderID  *int64  `json:"team_leader_id,omitempty"`
}
