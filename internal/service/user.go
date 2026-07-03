package service

import (
	"errors"
	"time"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// UserService defines the service layer for users
type UserService interface {
	CreateUser(user *model.User) error
	GetUserByGUID(guid string) (*model.User, error)
	GetAllUsers() ([]*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUserByGUID(guid string) error
	Login(email, password string) (string, error)
}

// userService implements UserService
type userService struct {
	repos       *repository.Container
	jwtSecret   []byte
	tokenExpiry time.Duration
}

// NewUserService creates a new user service
func NewUserService(repos *repository.Container, jwtSecret string, tokenExpiry time.Duration) UserService {
	return &userService{
		repos:       repos,
		jwtSecret:   []byte(jwtSecret),
		tokenExpiry: tokenExpiry,
	}
}

func (s *userService) CreateUser(user *model.User) error {
	// Use the transient Password field for hashing
	password := user.Password
	if password == "" {
		password = user.PasswordHash // fallback
	}

	// Hash the password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.PasswordHash = string(hashedPassword)
	user.Password = "" // clear transient field
	return s.repos.UserRepository.Create(user)
}

func (s *userService) GetUserByGUID(guid string) (*model.User, error) {
	return s.repos.UserRepository.GetByGUID(guid)
}

func (s *userService) GetAllUsers() ([]*model.User, error) {
	return s.repos.UserRepository.GetAll()
}

func (s *userService) UpdateUser(user *model.User) error {
	if user.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hash)
		user.Password = "" // clear transient field
	}
	return s.repos.UserRepository.Update(user)
}

func (s *userService) DeleteUserByGUID(guid string) error {
	return s.repos.UserRepository.DeleteByGUID(guid)
}

func (s *userService) Login(email, password string) (string, error) {
	user, err := s.repos.UserRepository.GetByEmail(email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	// Create JWT token
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["id"] = user.GUID
	claims["company_id"] = user.CompanyID
	claims["email"] = user.Email
	claims["role"] = user.Role
	claims["exp"] = time.Now().Add(s.tokenExpiry).Unix()
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
