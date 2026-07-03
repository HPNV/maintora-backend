package model

import (
	"time"

)

// AssetCategory represents a category for assets
type AssetCategory struct {
	GUID              string          `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID         string          `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company           Company         `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	Name              string          `gorm:"type:varchar(255);not null" json:"name"`
	Description       *string         `gorm:"type:text" json:"description,omitempty"`
	CreatedAt         time.Time       `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt         time.Time       `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt         *time.Time      `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (AssetCategory) TableName() string {
	return "asset_categories"
}
