package model

import (
	"time"
)

// User represents a system user
type User struct {
	GUID            string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID       string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company         Company   `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	Employee        *Employee `gorm:"foreignKey:UserID;references:id" json:"-"`
	Name            string    `gorm:"type:varchar(255);not null" json:"name"`
	Email           string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	PasswordHash    string    `gorm:"column:password_hash;type:text;not null" json:"-"` // Never expose password hash
	Password        string    `gorm:"-" json:"password"`                                 // Transient, for registration only
	Role            string    `gorm:"type:user_role;not null" json:"role"`
	Status          string    `gorm:"type:user_status;default:ACTIVE" json:"status"`
	LastLogin       *time.Time `gorm:"column:last_login;type:timestamptz" json:"last_login,omitempty"`
	FailedLoginAttempts int   `gorm:"column:failed_login_attempts;default:0" json:"-"`
	LockedUntil     *time.Time `gorm:"column:locked_until;type:timestamptz" json:"-"`
	PasswordChangedAt time.Time `gorm:"column:password_changed_at;type:timestamptz;default:now()" json:"-"`
	CreatedAt       time.Time  `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (User) TableName() string {
	return "users"
}
