package model

import (
	"time"

)

// MaintenanceScheduleTemplate represents a reusable maintenance template
type MaintenanceScheduleTemplate struct {
	GUID                      string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID                 string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company                   Company   `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	Name                      string    `gorm:"type:varchar(255);not null" json:"name"`
	Description               *string   `gorm:"type:text" json:"description,omitempty"`
	Frequency                 string    `gorm:"type:frequency;not null" json:"frequency"` // DAILY, WEEKLY, MONTHLY, QUARTERLY, YEARLY
	IntervalValue             int       `gorm:"column:interval_value;type:integer;not null;check:interval_value > 0" json:"interval_value"`
	EstimatedDurationMinutes  int       `gorm:"column:estimated_duration_minutes;type:integer;not null;check:estimated_duration_minutes > 0" json:"estimated_duration_minutes"`
	Priority                  string    `gorm:"type:priority;not null" json:"priority"` // LOW, MEDIUM, HIGH, CRITICAL
	IsActive                  bool      `gorm:"column:is_active;type:boolean;default:true" json:"is_active"`
	CreatedAt                 time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt                 time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt                 *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (MaintenanceScheduleTemplate) TableName() string {
	return "maintenance_schedule_templates"
}
