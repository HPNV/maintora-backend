package model

import (
	"time"

)

// ChecklistTemplate represents a checklist item within a maintenance template
type ChecklistTemplate struct {
	GUID                  string                     `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	MaintenanceTemplateID string                     `gorm:"column:maintenance_template_id;type:uuid;not null;index" json:"maintenance_template_id"`
	MaintenanceTemplate   MaintenanceScheduleTemplate `gorm:"foreignKey:MaintenanceTemplateID;references:id;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;-" json:"-"`
	Title                 string                     `gorm:"type:varchar(255);not null" json:"title"`
	Description           *string                    `gorm:"type:text" json:"description,omitempty"`
	SortOrder             int                        `gorm:"column:sort_order;type:integer;default:0;not null" json:"sort_order"`
	RequiredPhoto         bool                       `gorm:"column:required_photo;type:boolean;default:false" json:"required_photo"`
	IsCritical            bool                       `gorm:"column:is_critical;type:boolean;default:false" json:"is_critical"`
	CreatedAt             time.Time                  `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt             time.Time                  `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt             *time.Time                 `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (ChecklistTemplate) TableName() string {
	return "checklist_templates"
}
