package model

import (
	"time"

)

// Attachment represents an uploaded file attached to an entity
type Attachment struct {
	GUID         string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID    string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company      Company   `gorm:"foreignKey:CompanyID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	EntityType   string    `gorm:"column:entity_type;type:varchar(50);not null" json:"entity_type"` // work_order, asset, employee, checklist_result
	EntityID     string    `gorm:"column:entity_id;type:uuid;not null" json:"entity_id"`
	FileName     string    `gorm:"column:file_name;type:varchar(255);not null" json:"file_name"`
	StorageURL   string    `gorm:"column:storage_url;type:text;not null" json:"storage_url"`
	MIMEType     *string   `gorm:"column:mime_type;type:varchar(100)" json:"mime_type,omitempty"`
	FileSize     *int64    `gorm:"column:file_size;type:bigint" json:"file_size,omitempty"`
	UploadedByID *string   `gorm:"column:uploaded_by_id;type:uuid" json:"uploaded_by_id,omitempty"`
	UploadedBy   *Employee `gorm:"foreignKey:UploadedByID;references:id;constraint=OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	Description  *string   `gorm:"type:text" json:"description,omitempty"`
	IsPublic     bool      `gorm:"column:is_public;type:boolean;default:false" json:"is_public"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Attachment) TableName() string {
	return "attachments"
}
