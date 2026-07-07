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

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.User{}, &models.Employee{}))
	return db
}

func setupProfileRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Inject userID directly for tests (skip JWT parsing overhead)
	injectUser := func(userID uint) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextKeyUserID, userID)
			c.Next()
		}
	}

	h := NewProfileHandler(db)
	r.GET("/profile", injectUser(1), h.GetProfile)
	r.PUT("/profile", injectUser(1), h.UpdateProfile)

	// Unauthenticated group – no user injected, real JWT middleware
	unauth := r.Group("/unauth", middleware.JWTAuth())
	unauth.GET("/profile", h.GetProfile)

	return r
}

func seedEmployee(t *testing.T, db *gorm.DB) (models.User, models.Employee) {
	t.Helper()
	user := models.User{Email: "alice@example.com", HashedPassword: "hash", Role: models.RoleEmployee}
	require.NoError(t, db.Create(&user).Error)

	emp := models.Employee{
		UserID: user.ID, FirstName: "Alice", LastName: "Smith",
		Department: "Engineering", JobTitle: "Developer",
		Phone: "555-0100", Address: "1 Main St",
	}
	require.NoError(t, db.Create(&emp).Error)
	return user, emp
}

// ac-nrjK6mU-OJU: authenticated GET /profile → 200 with profile fields
func TestGetProfile_AuthenticatedReturns200(t *testing.T) {
	db := setupTestDB(t)
	_, emp := seedEmployee(t, db)
	r := setupProfileRouter(db)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/profile", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.Employee
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, emp.ID, got.ID)
	assert.Equal(t, emp.FirstName, got.FirstName)
	assert.Equal(t, emp.Phone, got.Phone)
}

// ac-menkYctrJxY: unauthenticated GET /profile → 401
func TestGetProfile_UnauthenticatedReturns401(t *testing.T) {
	db := setupTestDB(t)
	r := setupProfileRouter(db)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/unauth/profile", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ac-L-a0SWor_yE: authenticated PUT /profile with permitted fields → 200 + persisted
func TestUpdateProfile_PermittedFieldsUpdated(t *testing.T) {
	db := setupTestDB(t)
	_, emp := seedEmployee(t, db)
	r := setupProfileRouter(db)

	body := `{"phone":"555-9999","address":"99 New Rd"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify persistence
	var updated models.Employee
	require.NoError(t, db.First(&updated, emp.ID).Error)
	assert.Equal(t, "555-9999", updated.Phone)
	assert.Equal(t, "99 New Rd", updated.Address)
}

// ac-TzhifKd0Tms: job_title in payload is ignored
func TestUpdateProfile_RestrictedFieldsIgnored(t *testing.T) {
	db := setupTestDB(t)
	_, emp := seedEmployee(t, db)
	r := setupProfileRouter(db)

	body := `{"phone":"555-8888","address":"88 Oak Ave","job_title":"CEO","department":"Exec"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/profile", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var updated models.Employee
	require.NoError(t, db.First(&updated, emp.ID).Error)
	assert.Equal(t, "555-8888", updated.Phone)
	// Restricted fields must stay unchanged
	assert.Equal(t, emp.JobTitle, updated.JobTitle)
	assert.Equal(t, emp.Department, updated.Department)
}
