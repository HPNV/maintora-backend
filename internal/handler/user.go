package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	services *service.Container
}

// NewUserHandler creates a new user handler
func NewUserHandler(services *service.Container) *UserHandler {
	return &UserHandler{services: services}
}

// GetUsers godoc
// @Summary Get all users
// @Description Get all users
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} model.User
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	users, err := h.services.UserService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// GetUser godoc
// @Summary Get a user by GUID
// @Description Get a user by GUID
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {object} model.User
// @Router /users/{guid} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	guid := c.Param("guid")
	user, err := h.services.UserService.GetUserByGUID(guid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user
// @Tags users
// @Accept json
// @Produce json
// @Param user body model.User true "User object"
// @Success 201 {object} model.User
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.services.UserService.CreateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

// UpdateUser godoc
// @Summary Update a user
// @Description Update a user by GUID
// @Tags users
// @Accept json
// @Produce json
// @Param guid path string true "User GUID"
// @Param user body model.User true "User object"
// @Success 200 {object} model.User
// @Router /users/{guid} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	guid := c.Param("guid")
	var body struct {
		Password string `json:"password"`
		Email    string `json:"email"`
		Name     string `json:"name"`
		Role     string `json:"role"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existing, err := h.services.UserService.GetUserByGUID(guid)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if body.Password != "" {
		existing.Password = body.Password
	}
	if body.Email != "" {
		existing.Email = body.Email
	}
	if body.Name != "" {
		existing.Name = body.Name
	}
	if body.Role != "" {
		existing.Role = body.Role
	}

	if err := h.services.UserService.UpdateUser(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, existing)
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user by GUID
// @Tags users
// @Accept json
// @Produce json
// @Param guid path string true "User GUID"
// @Success 204 {object} nil
// @Router /users/{guid} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	guid := c.Param("guid")
	if err := h.services.UserService.DeleteUserByGUID(guid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// Login godoc
// @Summary Login a user
// @Description Login a user with email and password, returns JWT token
// @Tags users
// @Accept json
// @Produce json
// @Param credentials body model.User true "Login credentials"
// @Success 200 {object} map[string]string
// @Router /users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var credentials model.Credentials
	if err := c.ShouldBindJSON(&credentials); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.services.UserService.Login(credentials.Email, credentials.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
