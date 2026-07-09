package handlers

import (
	"net/http"
	"strconv"

	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type LeaveHandler struct {
	db *gorm.DB
}

func NewLeaveHandler(db *gorm.DB) *LeaveHandler {
	return &LeaveHandler{db: db}
}

// GetManagerLeaveRequests godoc
// @Summary     List pending leave requests
// @Tags        manager
// @Produce     json
// @Security    BearerAuth
// @Success     200 {array}  models.LeaveRequest
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Router      /manager/leave-requests [get]
func (h *LeaveHandler) GetManagerLeaveRequests(c *gin.Context) {
	var requests []models.LeaveRequest
	if err := h.db.Where("status = ?", models.LeaveStatusPending).Find(&requests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve leave requests"})
		return
	}
	c.JSON(http.StatusOK, requests)
}

// ApproveLeaveRequest godoc
// @Summary     Approve a leave request
// @Tags        manager
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Leave request ID"
// @Success     200 {object} models.LeaveRequest
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     409 {object} map[string]string
// @Router      /manager/leave-requests/{id}/approve [patch]
func (h *LeaveHandler) ApproveLeaveRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req models.LeaveRequest
	if err := h.db.First(&req, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "leave request not found"})
		return
	}

	if req.Status != models.LeaveStatusPending {
		c.JSON(http.StatusConflict, gin.H{"error": "leave request is not pending"})
		return
	}

	if err := h.db.Model(&req).Update("status", models.LeaveStatusApproved).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not approve leave request"})
		return
	}

	log.Info().Uint64("leave_request_id", id).Str("action", "approve").Msg("leave action")
	c.JSON(http.StatusOK, req)
}

// RejectLeaveRequest godoc
// @Summary     Reject a leave request
// @Tags        manager
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Leave request ID"
// @Success     200 {object} models.LeaveRequest
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Failure     409 {object} map[string]string
// @Router      /manager/leave-requests/{id}/reject [patch]
func (h *LeaveHandler) RejectLeaveRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req models.LeaveRequest
	if err := h.db.First(&req, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "leave request not found"})
		return
	}

	if req.Status != models.LeaveStatusPending {
		c.JSON(http.StatusConflict, gin.H{"error": "leave request is not pending"})
		return
	}

	if err := h.db.Model(&req).Update("status", models.LeaveStatusRejected).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reject leave request"})
		return
	}

	log.Info().Uint64("leave_request_id", id).Str("action", "reject").Msg("leave action")
	c.JSON(http.StatusOK, req)
}
