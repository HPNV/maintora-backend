package model

import (
	"time"

)

// Asset represents a piece of equipment or machinery
type Asset struct {
	GUID                 string          `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID            string          `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company              Company         `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	CategoryID           *string         `gorm:"column:category_id;type:uuid" json:"category_id,omitempty"`
	Category             *AssetCategory  `gorm:"foreignKey:CategoryID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	CategoryName         string          `gorm:"-" json:"category_name,omitempty"`
	LocationID           *string         `gorm:"column:location_id;type:uuid" json:"location_id,omitempty"`
	Location             *AssetLocation  `gorm:"foreignKey:LocationID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	LocationName         string          `gorm:"-" json:"location_name,omitempty"`
	AssetCode            string          `gorm:"column:asset_code;type:varchar(100);not null" json:"asset_code"`
	Name                 string          `gorm:"type:varchar(255);not null" json:"name"`
	Description          *string         `gorm:"type:text" json:"description,omitempty"`
	SerialNumber         *string         `gorm:"column:serial_number;type:varchar(255)" json:"serial_number,omitempty"`
	AssetTag             *string         `gorm:"column:asset_tag;type:varchar(100)" json:"asset_tag,omitempty"`
	Manufacturer         *string         `gorm:"type:varchar(255)" json:"manufacturer,omitempty"`
	Model                *string         `gorm:"type:varchar(255)" json:"model,omitempty"`
	PurchaseDate         *time.Time      `gorm:"column:purchase_date;type:date" json:"purchase_date,omitempty"`
	PurchasePrice        *float64        `gorm:"column:purchase_price;type:decimal(15,2)" json:"purchase_price,omitempty"`
	WarrantyUntil        *time.Time      `gorm:"column:warranty_until;type:date" json:"warranty_until,omitempty"`
	ExpectedLifeYears    *int            `gorm:"column:expected_life_years;type:integer" json:"expected_life_years,omitempty"`
	Status               string          `gorm:"type:asset_status;default:'ACTIVE'" json:"status"` // ACTIVE, UNDER_MAINTENANCE, BROKEN, RETIRED
	HealthStatus         string          `gorm:"column:health_status;type:asset_health;default:'GOOD'" json:"health_status"` // EXCELLENT, GOOD, WARNING, CRITICAL
	ImageURL             *string         `gorm:"column:image_url;type:text" json:"image_url,omitempty"`
	QRCodeData           *string         `gorm:"column:qr_code_data;type:text" json:"qr_code_data,omitempty"`
	LastMaintenanceDate  *time.Time      `gorm:"column:last_maintenance_date;type:timestamptz" json:"last_maintenance_date,omitempty"`
	NextMaintenanceDate  *time.Time      `gorm:"column:next_maintenance_date;type:timestamptz" json:"next_maintenance_date,omitempty"`
	CreatedAt            time.Time       `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt            *time.Time      `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Asset) TableName() string {
	return "assets"
}
