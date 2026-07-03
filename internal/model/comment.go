package model

import (
	"time"

)

// Comment represents a comment on a work order
type Comment struct {
	GUID            string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	WorkOrderID     string    `gorm:"column:work_order_id;type:uuid;not null;index" json:"work_order_id"`
	WorkOrder       WorkOrder `gorm:"foreignKey:WorkOrderID;references:id;constraint=OnUpdate:CASCADE,OnDelete:CASCADE;-" json:"-"`
	UserID          string    `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	User            User      `gorm:"foreignKey:UserID;references:id;constraint=OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	ParentCommentID *string   `gorm:"column:parent_comment_id;type:uuid" json:"parent_comment_id,omitempty"` // For threaded comments
	ParentComment   *Comment  `gorm:"foreignKey:ParentCommentID;references:id;constraint=OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	Message         string    `gorm:"type:text;not null" json:"message"`
	IsInternal      bool      `gorm:"column:is_internal;type:boolean;default:false" json:"is_internal"` // Internal comments not visible to clients
	CreatedAt       time.Time `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Comment) TableName() string {
	return "comments"
}
