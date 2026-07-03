package model

import (
	"time"
)

// Company represents a tenant organization
type Company struct {
	GUID               string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name               string    `gorm:"type:varchar(255);not null" json:"name"`
	LogoURL            *string   `gorm:"column:logo_url;type:text" json:"logo_url,omitempty"`
	Email              *string   `gorm:"type:varchar(255)" json:"email,omitempty"`
	Phone              *string   `gorm:"type:varchar(50)" json:"phone,omitempty"`
	Address            *string   `gorm:"type:text" json:"address,omitempty"`
	Timezone           string    `gorm:"type:varchar(50);default:UTC" json:"timezone"`
	SubscriptionPlan   *string   `gorm:"column:subscription_plan;type:varchar(100)" json:"subscription_plan,omitempty"`
	SubscriptionStatus *string   `gorm:"column:subscription_status;type:varchar(50)" json:"subscription_status,omitempty"`
	CreatedAt          time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt          *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Company) TableName() string {
	return "companies"
}
