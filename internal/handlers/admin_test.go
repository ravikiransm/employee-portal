package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupAdminRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	injectUser := func(userID uint, role models.Role) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextKeyUserID, userID)
			c.Set(middleware.ContextKeyRole, string(role))
			c.Next()
		}
	}

	h := NewAdminHandler(db)

	hrGroup := r.Group("/admin",
		injectUser(1, models.RoleHR),
		middleware.RequireRole(models.RoleHR, models.RoleAdministrator),
	)
	hrGroup.GET("/employees", h.ListEmployees)
	hrGroup.PUT("/employees/:id", h.UpdateEmployee)
	hrGroup.PUT("/employees/:id/leave-balance", h.UpdateLeaveBalance)

	empGroup := r.Group("/emp-admin",
		injectUser(2, models.RoleEmployee),
		middleware.RequireRole(models.RoleHR, models.RoleAdministrator),
	)
	empGroup.GET("/employees", h.ListEmployees)

	return r
}

func seedAdminEmployees(t *testing.T, db *gorm.DB) []models.Employee {
	t.Helper()
	users := []models.User{
		{Email: "bob@example.com", HashedPassword: "hash", Role: models.RoleEmployee},
		{Email: "carol@example.com", HashedPassword: "hash", Role: models.RoleEmployee},
	}
	for i := range users {
		require.NoError(t, db.Create(&users[i]).Error)
	}
	emps := []models.Employee{
		{UserID: users[0].ID, FirstName: "Bob", LastName: "Jones", Department: "Sales", JobTitle: "Rep", Phone: "555-0001", Address: "2 Oak St"},
		{UserID: users[1].ID, FirstName: "Carol", LastName: "Smith", Department: "HR", JobTitle: "Analyst", Phone: "555-0002", Address: "3 Elm St"},
	}
	for i := range emps {
		require.NoError(t, db.Create(&emps[i]).Error)
	}
	return emps
}

// ac-9r_oqhB7CZY: HR sends GET /admin/employees → 200 with list
func TestListEmployees_HRReturns200(t *testing.T) {
	db := setupTestDB(t)
	emps := seedAdminEmployees(t, db)
	r := setupAdminRouter(db)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin/employees", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	data, ok := body["data"].([]interface{})
	require.True(t, ok, "expected data array in response")
	assert.Len(t, data, len(emps))
}

// ac-21De7yk1Ku0: Employee-role user sends GET /admin/employees → 403
func TestListEmployees_EmployeeRoleForbidden(t *testing.T) {
	db := setupTestDB(t)
	r := setupAdminRouter(db)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/emp-admin/employees", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// ac-yFEo0UcKW3A: HR sends PUT /admin/employees/{id} with valid data → 200 + persisted
func TestUpdateEmployee_HRUpdatesReturns200(t *testing.T) {
	db := setupTestDB(t)
	emps := seedAdminEmployees(t, db)
	r := setupAdminRouter(db)

	body := `{"first_name":"Robert","last_name":"Jones","department":"Engineering","job_title":"Senior Rep","phone":"555-9999","address":"99 New Rd"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/admin/employees/%d", emps[0].ID), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.Employee
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, "Robert", got.FirstName)
	assert.Equal(t, "Senior Rep", got.JobTitle)

	var persisted models.Employee
	require.NoError(t, db.First(&persisted, emps[0].ID).Error)
	assert.Equal(t, "Robert", persisted.FirstName)
	assert.Equal(t, "Engineering", persisted.Department)
}

// ac-tRWC7buQoR8: HR sends PUT /admin/employees/{nonexistent_id} → 404
func TestUpdateEmployee_NotFoundReturns404(t *testing.T) {
	db := setupTestDB(t)
	r := setupAdminRouter(db)

	body := `{"first_name":"Ghost"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, "/admin/employees/9999", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ac-S8gIo8hY0Kg: HR sends PUT /admin/employees/{id}/leave-balance → 200 + persisted
func TestUpdateLeaveBalance_HRUpdatesReturns200(t *testing.T) {
	db := setupTestDB(t)
	emps := seedAdminEmployees(t, db)
	r := setupAdminRouter(db)

	body := `{"leave_balance":15.5}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("/admin/employees/%d/leave-balance", emps[0].ID), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.Employee
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, 15.5, got.LeaveBalance)

	var persisted models.Employee
	require.NoError(t, db.First(&persisted, emps[0].ID).Error)
	assert.Equal(t, 15.5, persisted.LeaveBalance)
}
