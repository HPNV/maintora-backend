package handler

import (
	"net/http"

	"github.com/HPNV/maintora_backend/internal/model"
	"github.com/HPNV/maintora_backend/internal/service"
	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct {
	services *service.Container
}

func NewEmployeeHandler(services *service.Container) *EmployeeHandler {
	return &EmployeeHandler{services: services}
}

func (h *EmployeeHandler) GetEmployees(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	employees, err := h.services.EmployeeService.GetEmployeesByCompanyID(cid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, employees)
}

type CreateEmployeeRequest struct {
	EmployeeCode string `json:"employee_code" binding:"required"`
	FullName     string `json:"full_name" binding:"required"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Department   string `json:"department"`
	Position     string `json:"position"`
	Password     string `json:"password"`
}

// CreateEmployee creates a new employee — also creates a user account if email is provided.
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	companyID, _ := c.Get("companyID")
	cid, ok := companyID.(string)
	if !ok || cid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company context missing"})
		return
	}

	var req CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create user account if email is provided
	var userID string
	if req.Email != "" {
		password := req.Password
		if password == "" {
			password = "maintora123" // default password
		}
		user := &model.User{
			CompanyID: cid,
			Email:     req.Email,
			Password:  password,
			Role:      "EMPLOYEE",
		}
		if err := h.services.UserService.CreateUser(user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		userID = user.GUID
	}

	// Create employee
	emp := model.Employee{
		CompanyID:    cid,
		UserID:       userID,
		EmployeeCode: req.EmployeeCode,
		FullName:     req.FullName,
		Status:       "ACTIVE",
	}
	if req.Email != "" {
		emp.Email = &req.Email
	}
	if req.Phone != "" {
		emp.Phone = &req.Phone
	}
	if req.Department != "" {
		emp.Department = &req.Department
	}
	if req.Position != "" {
		emp.Position = &req.Position
	}

	if err := h.services.EmployeeService.CreateEmployee(&emp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, emp)
}
