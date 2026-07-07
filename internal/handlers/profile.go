package handlers

import (
	"net/http"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProfileHandler struct {
	db *gorm.DB
}

func NewProfileHandler(db *gorm.DB) *ProfileHandler {
	return &ProfileHandler{db: db}
}

// GetProfile godoc
// @Summary     Get own profile
// @Tags        profile
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} models.Employee
// @Failure     401 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /profile [get]
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint(middleware.ContextKeyUserID)

	var emp models.Employee
	if err := h.db.Where("user_id = ?", userID).First(&emp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}

	c.JSON(http.StatusOK, emp)
}

type updateProfileRequest struct {
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

// UpdateProfile godoc
// @Summary     Update own profile
// @Tags        profile
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body updateProfileRequest true "Permitted fields"
// @Success     200 {object} models.Employee
// @Failure     400 {object} map[string]string
// @Failure     401 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /profile [put]
func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint(middleware.ContextKeyUserID)

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var emp models.Employee
	if err := h.db.Where("user_id = ?", userID).First(&emp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "profile not found"})
		return
	}

	// Only permitted fields are updated; restricted fields (job_title, department,
	// first_name, last_name) are never touched here even if present in the payload.
	if err := h.db.Model(&emp).Updates(map[string]interface{}{
		"phone":   req.Phone,
		"address": req.Address,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update profile"})
		return
	}

	c.JSON(http.StatusOK, emp)
}
