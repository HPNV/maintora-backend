package model

import (
	"time"

)

// MaintenanceHistory represents a completed maintenance record
type MaintenanceHistory struct {
	GUID            string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID       string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company         Company   `gorm:"foreignKey:CompanyID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	AssetID         string    `gorm:"column:asset_id;type:uuid;not null" json:"asset_id"`
	Asset           Asset     `gorm:"foreignKey:AssetID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	WorkOrderID     string    `gorm:"column:work_order_id;type:uuid;not null" json:"work_order_id"`
	WorkOrder       WorkOrder `gorm:"foreignKey:WorkOrderID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	EmployeeID      string    `gorm:"column:employee_id;type:uuid;not null" json:"employee_id"`
	Employee        Employee  `gorm:"foreignKey:EmployeeID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	PerformedAt     time.Time `gorm:"column:performed_at;type:timestamptz;not null" json:"performed_at"`
	CompletedAt     time.Time `gorm:"column:completed_at;type:timestamptz;not null" json:"completed_at"`
	DurationMinutes int       `gorm:"column:duration_minutes;type:integer;not null;check:duration_minutes >= 0" json:"duration_minutes"`
	Result          string    `gorm:"type:maintenance_result;not null" json:"result"` // PASSED, FAILED, REPAIR_REQUIRED
	PartsUsed       *string   `gorm:"column:parts_used;type:text" json:"parts_used,omitempty"` // JSON array
	PartsCost       *float64  `gorm:"column:parts_cost;type:decimal(15,2);default:0" json:"parts_cost,omitempty"`
	LaborCost       *float64  `gorm:"column:labor_cost;type:decimal(15,2);default:0" json:"labor_cost,omitempty"`
	TotalCost       *float64  `gorm:"column:total_cost;type:decimal(15,2)" json:"total_cost,omitempty"` // Calculated as parts_cost + labor_cost
	Notes           *string   `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt       time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (MaintenanceHistory) TableName() string {
	return "maintenance_history"
}
