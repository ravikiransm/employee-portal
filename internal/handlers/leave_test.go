package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupLeaveTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.User{}, &models.Employee{}, &models.LeaveRequest{}))
	return db
}

func setupLeaveRouter(db *gorm.DB, role models.Role) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	injectUser := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, uint(1))
		c.Set(middleware.ContextKeyRole, string(role))
		c.Next()
	}

	h := NewLeaveHandler(db)
	managerGroup := r.Group("/manager", injectUser, middleware.RequireRole(models.RoleManager, models.RoleHR))
	managerGroup.GET("/leave-requests", h.GetManagerLeaveRequests)
	managerGroup.PATCH("/leave-requests/:id/approve", h.ApproveLeaveRequest)
	managerGroup.PATCH("/leave-requests/:id/reject", h.RejectLeaveRequest)

	// Unauthenticated group using real JWT middleware to test 401/403
	unauthGroup := r.Group("/employee", func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, uint(2))
		c.Set(middleware.ContextKeyRole, string(models.RoleEmployee))
		c.Next()
	}, middleware.RequireRole(models.RoleManager, models.RoleHR))
	unauthGroup.GET("/leave-requests", h.GetManagerLeaveRequests)

	return r
}

func seedLeaveRequest(t *testing.T, db *gorm.DB, status models.LeaveStatus) models.LeaveRequest {
	t.Helper()
	lr := models.LeaveRequest{
		EmployeeID: 1,
		Type:       "annual",
		StartDate:  time.Now(),
		EndDate:    time.Now().Add(24 * time.Hour),
		Status:     status,
		Comments:   "test",
	}
	require.NoError(t, db.Create(&lr).Error)
	return lr
}

// ac-bxkDJ9sDYQI: Manager GET /manager/leave-requests → 200 with pending requests
func TestGetManagerLeaveRequests_ManagerReturns200(t *testing.T) {
	db := setupLeaveTestDB(t)
	seedLeaveRequest(t, db, models.LeaveStatusPending)
	seedLeaveRequest(t, db, models.LeaveStatusApproved) // should not appear

	r := setupLeaveRouter(db, models.RoleManager)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/manager/leave-requests", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got []models.LeaveRequest
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Len(t, got, 1)
	assert.Equal(t, models.LeaveStatusPending, got[0].Status)
}

// ac-9niq0Gs0f1w: Employee-role GET /manager/leave-requests → 403
func TestGetManagerLeaveRequests_EmployeeRoleForbidden(t *testing.T) {
	db := setupLeaveTestDB(t)
	r := setupLeaveRouter(db, models.RoleEmployee)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/employee/leave-requests", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// ac-MVJrGzozpOs: Manager PATCH approve on PENDING → 200 + status APPROVED
func TestApproveLeaveRequest_PendingReturns200(t *testing.T) {
	db := setupLeaveTestDB(t)
	lr := seedLeaveRequest(t, db, models.LeaveStatusPending)
	r := setupLeaveRouter(db, models.RoleManager)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPatch, "/manager/leave-requests/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.LeaveRequest
	require.NoError(t, db.First(&got, lr.ID).Error)
	assert.Equal(t, models.LeaveStatusApproved, got.Status)
}

// ac-Bhn401RWdqU: approve on already-APPROVED request → 409 Conflict
func TestApproveLeaveRequest_NonPendingReturns409(t *testing.T) {
	db := setupLeaveTestDB(t)
	seedLeaveRequest(t, db, models.LeaveStatusApproved)
	r := setupLeaveRouter(db, models.RoleManager)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPatch, "/manager/leave-requests/1/approve", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

// ac-ZNJE5QqSMtg: Manager PATCH reject on PENDING → 200 + status REJECTED
func TestRejectLeaveRequest_PendingReturns200(t *testing.T) {
	db := setupLeaveTestDB(t)
	lr := seedLeaveRequest(t, db, models.LeaveStatusPending)
	r := setupLeaveRouter(db, models.RoleManager)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPatch, "/manager/leave-requests/1/reject", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.LeaveRequest
	require.NoError(t, db.First(&got, lr.ID).Error)
	assert.Equal(t, models.LeaveStatusRejected, got.Status)
}

// reject on already-REJECTED request → 409 Conflict
func TestRejectLeaveRequest_NonPendingReturns409(t *testing.T) {
	db := setupLeaveTestDB(t)
	seedLeaveRequest(t, db, models.LeaveStatusRejected)
	r := setupLeaveRouter(db, models.RoleManager)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPatch, "/manager/leave-requests/1/reject", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}
