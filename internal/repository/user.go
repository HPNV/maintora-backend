package repository

import (
	"github.com/HPNV/maintora_backend/internal/model"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *model.User) error
	GetByGUID(guid string) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	GetAll() ([]*model.User, error)
	Update(user *model.User) error
	DeleteByGUID(guid string) error
	GetDB() *gorm.DB
}

// userRepository implements UserRepository
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *model.User) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Create(user).Error
}

func (r *userRepository) GetByGUID(guid string) (*model.User, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var user model.User
	err := r.db.Where("id = ?", guid).First(&user).Error
	return &user, err
}

func (r *userRepository) GetByEmail(email string) (*model.User, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepository) GetAll() ([]*model.User, error) {
	if r.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	var users []*model.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *userRepository) Update(user *model.User) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Save(user).Error
}

func (r *userRepository) DeleteByGUID(guid string) error {
	if r.db == nil {
		return gorm.ErrInvalidDB
	}
	return r.db.Where("id = ?", guid).Delete(&model.User{}).Error
}

func (r *userRepository) GetDB() *gorm.DB {
	return r.db
}
