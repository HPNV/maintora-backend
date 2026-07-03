package model

import (
	"time"
)

// Employee represents an employee personnel record
type Employee struct {
	GUID                  string    `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	CompanyID             string    `gorm:"column:company_id;type:uuid;not null;index" json:"company_id"`
	Company               Company   `gorm:"foreignKey:CompanyID;references:id;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;-" json:"-"`
	UserID                string    `gorm:"column:user_id;type:uuid;not null;unique" json:"user_id"`
	User                  User      `gorm:"foreignKey:UserID;references:id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;-" json:"-"`
	EmployeeCode          string    `gorm:"column:employee_code;type:varchar(50);not null;uniqueIndex:idx_employee_company_code" json:"employee_code"`
	FullName              string    `gorm:"column:full_name;type:varchar(255);not null" json:"full_name"`
	Phone                 *string   `gorm:"type:varchar(50)" json:"phone,omitempty"`
	Email                 *string   `gorm:"type:varchar(255)" json:"email,omitempty"`
	Department            *string   `gorm:"type:varchar(100)" json:"department,omitempty"`
	Position              *string   `gorm:"type:varchar(100)" json:"position,omitempty"`
	AvatarURL             *string   `gorm:"column:avatar_url;type:text" json:"avatar_url,omitempty"`
	HireDate              *time.Time `gorm:"column:hire_date;type:date" json:"hire_date,omitempty"`
	Status                string    `gorm:"type:employee_status;default:ACTIVE" json:"status"`
	CreatedAt             time.Time  `gorm:"column:created_at;type:timestamptz;default:now()" json:"created_at"`
	UpdatedAt             time.Time  `gorm:"column:updated_at;type:timestamptz;default:now()" json:"updated_at"`
	DeletedAt             *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"-"`
}

// TableName overrides the table name used by GORM
func (Employee) TableName() string {
	return "employees"
}
