package handlers

import (
	"net/http"
	"time"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LeaveHandler struct {
	db *gorm.DB
}

func NewLeaveHandler(db *gorm.DB) *LeaveHandler {
	return &LeaveHandler{db: db}
}

type createLeaveRequestBody struct {
	Type      string `json:"type"       binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date"   binding:"required"`
	Comments  string `json:"comments"`
}

// CreateLeaveRequest godoc
// @Summary     Submit a leave request
// @Tags        leave
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body createLeaveRequestBody true "Leave request details"
// @Success     201 {object} models.LeaveRequest
// @Failure     400 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     422 {object} map[string]string
// @Router      /leave-requests [post]
func (h *LeaveHandler) CreateLeaveRequest(c *gin.Context) {
	userID := c.GetUint(middleware.ContextKeyUserID)

	var req createLeaveRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	const dateFmt = "2006-01-02"
	startDate, err := time.Parse(dateFmt, req.StartDate)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "start_date must be in YYYY-MM-DD format"})
		return
	}
	endDate, err := time.Parse(dateFmt, req.EndDate)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "end_date must be in YYYY-MM-DD format"})
		return
	}

	if startDate.After(endDate) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "start_date must not be after end_date"})
		return
	}

	var emp models.Employee
	if err := h.db.Where("user_id = ?", userID).First(&emp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee profile not found"})
		return
	}

	lr := models.LeaveRequest{
		EmployeeID: emp.ID,
		Type:       req.Type,
		StartDate:  startDate,
		EndDate:    endDate,
		Status:     models.LeaveStatusPending,
		Comments:   req.Comments,
	}
	if err := h.db.Create(&lr).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create leave request"})
		return
	}

	c.JSON(http.StatusCreated, lr)
}
