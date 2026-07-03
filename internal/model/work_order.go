package model

import (
	"time"

)

// WorkOrder represents a maintenance task to be performed
type WorkOrder struct {
	GUID                string              `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID           string              `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company             Company             `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	AssetID             string              `gorm:"column:asset_id;type:uuid;not null;index" json:"asset_id"`
	Asset               Asset               `gorm:"foreignKey:AssetID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	ScheduleID          *string             `gorm:"column:schedule_id;type:uuid" json:"schedule_id,omitempty"`
	Schedule            *MaintenanceSchedule `gorm:"foreignKey:ScheduleID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	AssignedEmployeeID  *string             `gorm:"column:assigned_employee_id;type:uuid" json:"assigned_employee_id,omitempty"`
	AssignedEmployee    *Employee           `gorm:"foreignKey:AssignedEmployeeID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	Title               string              `gorm:"type:varchar(255);not null" json:"title"`
	Description         *string             `gorm:"type:text" json:"description,omitempty"`
	Priority            string              `gorm:"type:priority;not null" json:"priority"`
	Status              string              `gorm:"type:work_order_status;default:'SCHEDULED'" json:"status"`
	ScheduledDate       time.Time           `gorm:"column:scheduled_date;type:timestamptz;not null" json:"scheduled_date"`
	StartedAt           *time.Time          `gorm:"column:started_at;type:timestamptz" json:"started_at,omitempty"`
	CompletedAt         *time.Time          `gorm:"column:completed_at;type:timestamptz" json:"completed_at,omitempty"`
	VerifiedAt          *time.Time          `gorm:"column:verified_at;type:timestamptz" json:"verified_at,omitempty"`
	VerifiedByID        *string             `gorm:"column:verified_by;type:uuid" json:"verified_by_id,omitempty"`
	VerifiedBy          *Employee           `gorm:"foreignKey:VerifiedByID;references:id;constraint=OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	RevisionNote        *string             `gorm:"column:revision_note;type:text" json:"revision_note,omitempty"`
	CreatedAt           time.Time           `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt           time.Time           `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt           *time.Time          `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (WorkOrder) TableName() string {
	return "work_orders"
}
