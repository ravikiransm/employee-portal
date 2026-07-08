package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

func seedLeaveEmployee(t *testing.T, db *gorm.DB) (models.User, models.Employee) {
	t.Helper()
	user := models.User{Email: "bob@example.com", HashedPassword: "hash", Role: models.RoleEmployee}
	require.NoError(t, db.Create(&user).Error)
	emp := models.Employee{UserID: user.ID, FirstName: "Bob", LastName: "Jones"}
	require.NoError(t, db.Create(&emp).Error)
	return user, emp
}

func setupLeaveRouter(db *gorm.DB, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	inject := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Next()
	}
	h := NewLeaveHandler(db)
	r.POST("/leave-requests", inject, h.CreateLeaveRequest)
	return r
}

// ac--AI_OcTYP0k: valid request → 201 with PENDING status
func TestCreateLeaveRequest_ValidReturns201WithPendingStatus(t *testing.T) {
	db := setupLeaveTestDB(t)
	user, _ := seedLeaveEmployee(t, db)
	r := setupLeaveRouter(db, user.ID)

	body := `{"type":"Annual","start_date":"2026-08-01","end_date":"2026-08-05"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/leave-requests", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var got models.LeaveRequest
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, models.LeaveStatusPending, got.Status)
	assert.Equal(t, "Annual", got.Type)

	// Verify record persisted in DB
	var dbRecord models.LeaveRequest
	require.NoError(t, db.First(&dbRecord, got.ID).Error)
	assert.Equal(t, models.LeaveStatusPending, dbRecord.Status)
}

// ac-booSU42Y0oY: start_date after end_date → 422
func TestCreateLeaveRequest_InvalidDateRangeReturns422(t *testing.T) {
	db := setupLeaveTestDB(t)
	user, _ := seedLeaveEmployee(t, db)
	r := setupLeaveRouter(db, user.ID)

	body := `{"type":"Sick","start_date":"2026-08-10","end_date":"2026-08-05"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/leave-requests", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)

	var errResp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &errResp))
	assert.NotEmpty(t, errResp["error"])
}
