package model

import (
	"time"

)

// ActivityLog represents an audit log entry for tracking changes
type ActivityLog struct {
	GUID              string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID         string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company           Company   `gorm:"foreignKey:CompanyID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	UserID            *string   `gorm:"column:user_id;type:uuid" json:"user_id,omitempty"` // System actions might not have a user
	User              *User     `gorm:"foreignKey:UserID;references:id;constraint=OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	Action            string    `gorm:"type:varchar(100);not null" json:"action"` // CREATE, READ, UPDATE, DELETE, LOGIN, LOGOUT, FAILED_LOGIN, ASSIGN, COMPLETE, VERIFY
	EntityType        string    `gorm:"column:entity_type;type:varchar(50);not null" json:"entity_type"` // work_order, asset, employee, etc.
	EntityID          string    `gorm:"column:entity_id;type:uuid;not null" json:"entity_id"`
	OldData           *string   `gorm:"column:old_data;type:text" json:"old_data,omitempty"` // JSON string of previous state
	NewData           *string   `gorm:"column:new_data;type:text" json:"new_data,omitempty"` // JSON string of new state
	ChangeDescription *string   `gorm:"column:change_description;type:text" json:"change_description,omitempty"` // Human-readable description of what changed
	IPAddress         *string   `gorm:"column:ip_address;type:inet" json:"ip_address,omitempty"`
	UserAgent         *string   `gorm:"column:user_agent;type:text" json:"user_agent,omitempty"`
	SessionID         *string   `gorm:"column:session_id;type:varchar(255)" json:"session_id,omitempty"`
	CreatedAt         time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt         *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (ActivityLog) TableName() string {
	return "activity_logs"
}
