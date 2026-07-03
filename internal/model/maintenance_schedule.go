package model

import (
	"time"

)

// MaintenanceSchedule represents a scheduled maintenance for an asset
type MaintenanceSchedule struct {
	GUID                  string                     `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID             string                     `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company               Company                    `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	AssetID               string                     `gorm:"column:asset_id;type:uuid;not null;index" json:"asset_id"`
	Asset                 Asset                      `gorm:"foreignKey:AssetID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	MaintenanceTemplateID string                     `gorm:"column:maintenance_template_id;type:uuid;not null;index" json:"maintenance_template_id"`
	MaintenanceTemplate   MaintenanceScheduleTemplate `gorm:"foreignKey:MaintenanceTemplateID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	AssignedEmployeeID    *string                    `gorm:"column:assigned_employee_id;type:uuid" json:"assigned_employee_id,omitempty"`
	AssignedEmployee      *Employee                  `gorm:"foreignKey:AssignedEmployeeID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	NextDueDate           time.Time                  `gorm:"column:next_due_date;type:timestamptz;not null" json:"next_due_date"`
	StartDate             time.Time                  `gorm:"column:start_date;type:timestamptz;not null" json:"start_date"`
	IsActive              bool                       `gorm:"column:is_active;type:boolean;default:true" json:"is_active"`
	CreatedAt             time.Time                  `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt             time.Time                  `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt             *time.Time                 `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (MaintenanceSchedule) TableName() string {
	return "maintenance_schedules"
}
