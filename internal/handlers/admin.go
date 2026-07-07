package handlers

import (
	"net/http"
	"strconv"

	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

// ListEmployees godoc
// @Summary     List all employees
// @Tags        admin
// @Produce     json
// @Security    BearerAuth
// @Param       page  query int false "Page number (default 1)"
// @Param       limit query int false "Page size (default 20, max 100)"
// @Success     200 {object} map[string]interface{}
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Router      /admin/employees [get]
func (h *AdminHandler) ListEmployees(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var total int64
	h.db.Model(&models.Employee{}).Count(&total)

	var employees []models.Employee
	if err := h.db.Offset(offset).Limit(limit).Find(&employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch employees"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  employees,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

type updateEmployeeRequest struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Department string `json:"department"`
	JobTitle   string `json:"job_title"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
}

// UpdateEmployee godoc
// @Summary     Update an employee's profile (HR)
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path int                   true "Employee ID"
// @Param       body body updateEmployeeRequest true "Profile fields to update"
// @Success     200 {object} models.Employee
// @Failure     400 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /admin/employees/{id} [put]
func (h *AdminHandler) UpdateEmployee(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid employee id"})
		return
	}

	var req updateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var emp models.Employee
	if err := h.db.First(&emp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
		return
	}

	if err := h.db.Model(&emp).Updates(map[string]interface{}{
		"first_name":  req.FirstName,
		"last_name":   req.LastName,
		"department":  req.Department,
		"job_title":   req.JobTitle,
		"phone":       req.Phone,
		"address":     req.Address,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update employee"})
		return
	}

	// Reload to return the up-to-date record.
	h.db.First(&emp, id)
	c.JSON(http.StatusOK, emp)
}

type updateLeaveBalanceRequest struct {
	LeaveBalance *float64 `json:"leave_balance" binding:"required"`
}

// UpdateLeaveBalance godoc
// @Summary     Update an employee's leave balance (HR)
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id   path int                       true "Employee ID"
// @Param       body body updateLeaveBalanceRequest true "New leave balance"
// @Success     200 {object} models.Employee
// @Failure     400 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /admin/employees/{id}/leave-balance [put]
func (h *AdminHandler) UpdateLeaveBalance(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid employee id"})
		return
	}

	var req updateLeaveBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var emp models.Employee
	if err := h.db.First(&emp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
		return
	}

	if err := h.db.Model(&emp).Update("leave_balance", *req.LeaveBalance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update leave balance"})
		return
	}

	h.db.First(&emp, id)
	c.JSON(http.StatusOK, emp)
}
