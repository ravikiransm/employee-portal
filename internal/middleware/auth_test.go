package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

const testSecret = "test-secret-key"

func init() {
	gin.SetMode(gin.TestMode)
	os.Setenv("JWT_SECRET", testSecret)
}

func newRouter() *gin.Engine {
	r := gin.New()
	protected := r.Group("/protected", middleware.JWTAuth())
	protected.GET("/ping", func(c *gin.Context) {
		uid, _ := c.Get(middleware.ContextKeyUserID)
		role, _ := c.Get(middleware.ContextKeyRole)
		c.JSON(http.StatusOK, gin.H{"user_id": uid, "role": role})
	})
	return r
}

func makeToken(t *testing.T, userID uint, role string, expiry time.Duration) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":  float64(userID),
		"role": role,
		"exp":  time.Now().Add(expiry).Unix(),
		"iat":  time.Now().Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return signed
}

func TestJWTAuth_ValidToken_AllowsRequest(t *testing.T) {
	r := newRouter()
	token := makeToken(t, 42, "employee", time.Hour)

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	body := w.Body.String()
	assert.Contains(t, body, `"user_id"`)
	assert.Contains(t, body, `"role"`)
}

func TestJWTAuth_MissingToken_Returns401(t *testing.T) {
	r := newRouter()

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_MalformedToken_Returns401(t *testing.T) {
	r := newRouter()

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	req.Header.Set("Authorization", "Bearer not.a.valid.token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_ExpiredToken_Returns401(t *testing.T) {
	r := newRouter()
	token := makeToken(t, 42, "employee", -time.Minute)

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_WrongSecret_Returns401(t *testing.T) {
	r := newRouter()

	claims := jwt.MapClaims{
		"sub":  float64(1),
		"role": "employee",
		"exp":  time.Now().Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, _ := tok.SignedString([]byte("wrong-secret"))

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_ContextContainsUserIDAndRole(t *testing.T) {
	r := newRouter()
	token := makeToken(t, 7, "hr", time.Hour)

	req := httptest.NewRequest(http.MethodGet, "/protected/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"role":"hr"`)
}

// RBAC middleware tests

func requireRoles(roles ...models.Role) gin.HandlerFunc {
	return middleware.RequireRole(roles...)
}

func TestRequireRole_CorrectRole_AllowsAccess(t *testing.T) {
	r := gin.New()
	protected := r.Group("/secure", middleware.JWTAuth(), requireRoles(models.RoleHR, models.RoleAdministrator))
	protected.GET("/data", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token := makeToken(t, 1, "hr", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/secure/data", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_InsufficientRole_Returns403(t *testing.T) {
	r := gin.New()
	protected := r.Group("/secure", middleware.JWTAuth(), requireRoles(models.RoleHR, models.RoleAdministrator))
	protected.GET("/data", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token := makeToken(t, 2, "employee", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/secure/data", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestRequireRole_AdministratorCanAccessAdminRoute(t *testing.T) {
	r := gin.New()
	protected := r.Group("/admin", middleware.JWTAuth(), requireRoles(models.RoleAdministrator))
	protected.GET("/panel", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token := makeToken(t, 3, "administrator", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/admin/panel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_ManagerCannotAccessAdminRoute(t *testing.T) {
	r := gin.New()
	protected := r.Group("/admin", middleware.JWTAuth(), requireRoles(models.RoleAdministrator))
	protected.GET("/panel", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token := makeToken(t, 4, "manager", time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/admin/panel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
