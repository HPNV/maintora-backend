package model

import (
	"time"
)

// ChecklistResult represents the result of a checklist item for a work order
type ChecklistResult struct {
	GUID                string            `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	WorkOrderID         string            `gorm:"column:work_order_id;type:uuid;not null;index" json:"work_order_id"`
	WorkOrder           WorkOrder         `gorm:"foreignKey:WorkOrderID;references:id;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;-" json:"-"`
	ChecklistTemplateID string            `gorm:"column:checklist_template_id;type:uuid;not null;index" json:"checklist_template_id"`
	ChecklistTemplate   ChecklistTemplate `gorm:"foreignKey:ChecklistTemplateID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	Status              string            `gorm:"type:checklist_status;not null" json:"status"` // PASSED, FAILED, NOT_APPLICABLE
	Notes               *string           `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt           time.Time         `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt           time.Time         `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt           *time.Time        `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (ChecklistResult) TableName() string {
	return "checklist_results"
}
