package model

import (
	"time"

)

// Notification represents a notification sent to a user
type Notification struct {
	GUID              string     `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID         string     `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company           Company    `gorm:"foreignKey:CompanyID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	UserID            string     `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	User              User       `gorm:"foreignKey:UserID;references:id;constraint=OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	Title             string     `gorm:"type:varchar(255);not null" json:"title"`
	Message           string     `gorm:"type:text;not null" json:"message"`
	NotificationType  string     `gorm:"column:notification_type;type:varchar(50);not null" json:"notification_type"` // work_order_assigned, work_order_due, work_overdue, maintenance_due, inventory_low, system_alert, message
	Priority          string     `gorm:"type:priority;not null" json:"priority"` // LOW, MEDIUM, HIGH, CRITICAL
	IsRead            bool       `gorm:"column:is_read;type:boolean;default:false" json:"is_read"`
	ReadAt            *time.Time `gorm:"column:read_at;type:timestamptz" json:"read_at,omitempty"`
	RelatedEntityType *string    `gorm:"column:related_entity_type;type:varchar(50)" json:"related_entity_type,omitempty"` // work_order, asset, etc.
	RelatedEntityID   *string    `gorm:"column:related_entity_id;type:uuid" json:"related_entity_id,omitempty"`
	ActionURL         *string    `gorm:"column:action_url;type:text" json:"action_url,omitempty"`
	ExpiresAt         *time.Time `gorm:"column:expires_at;type:timestamptz" json:"expires_at,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt         *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Notification) TableName() string {
	return "notifications"
}
