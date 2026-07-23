package handlers

import (
	"fmt"
	"io"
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

type mockStorage struct{}

func (m *mockStorage) Read(_ string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("file-content")), nil
}

func setupDocumentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.User{}, &models.Employee{}, &models.Document{}))
	return db
}

func setupDocumentRouter(db *gorm.DB, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	injectUser := func(c *gin.Context) {
		c.Set(middleware.ContextKeyUserID, userID)
		c.Next()
	}

	h := NewDocumentHandler(db, &mockStorage{})
	r.GET("/documents", injectUser, h.GetDocuments)
	r.GET("/documents/:id/download", injectUser, h.DownloadDocument)

	return r
}

func seedDocumentData(t *testing.T, db *gorm.DB) (models.User, models.Employee, models.Document) {
	t.Helper()
	user := models.User{Email: "bob@example.com", HashedPassword: "hash", Role: models.RoleEmployee}
	require.NoError(t, db.Create(&user).Error)
	emp := models.Employee{UserID: user.ID, FirstName: "Bob", LastName: "Jones"}
	require.NoError(t, db.Create(&emp).Error)
	doc := models.Document{
		EmployeeID:  emp.ID,
		Type:        "payslip",
		FileName:    "payslip_jan.pdf",
		StoragePath: "/storage/payslip_jan.pdf",
		UploadedBy:  1,
	}
	require.NoError(t, db.Create(&doc).Error)
	return user, emp, doc
}

// ac-ZgdwEt71jK8: authenticated GET /documents → 200 with only that employee's documents
func TestGetDocuments_ReturnsOwnDocuments(t *testing.T) {
	db := setupDocumentTestDB(t)
	user, _, doc := seedDocumentData(t, db)
	r := setupDocumentRouter(db, user.ID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/documents", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), doc.FileName)
}

// ac-ZgdwEt71jK8: employee cannot see documents from another employee
func TestGetDocuments_DoesNotReturnOtherEmployeeDocs(t *testing.T) {
	db := setupDocumentTestDB(t)
	_, _, _ = seedDocumentData(t, db) // bob's doc

	// create alice with no documents
	alice := models.User{Email: "alice@example.com", HashedPassword: "hash", Role: models.RoleEmployee}
	require.NoError(t, db.Create(&alice).Error)
	aliceEmp := models.Employee{UserID: alice.ID, FirstName: "Alice", LastName: "Smith"}
	require.NoError(t, db.Create(&aliceEmp).Error)

	r := setupDocumentRouter(db, alice.ID)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/documents", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "[]", strings.TrimSpace(w.Body.String()))
}

// ac-oQdWW1c8nUo: employee downloads own document → 200 with correct Content-Type
func TestDownloadDocument_OwnDocument_Returns200(t *testing.T) {
	db := setupDocumentTestDB(t)
	user, _, doc := seedDocumentData(t, db)
	r := setupDocumentRouter(db, user.ID)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/documents/%d/download", doc.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/pdf")
	assert.Equal(t, "file-content", w.Body.String())
}

// ac-eMBxmL-dajQ: employee downloads another employee's doc → 403
func TestDownloadDocument_OtherEmployeeDoc_Returns403(t *testing.T) {
	db := setupDocumentTestDB(t)
	_, _, doc := seedDocumentData(t, db) // bob's doc

	other := models.User{Email: "other@example.com", HashedPassword: "hash", Role: models.RoleEmployee}
	require.NoError(t, db.Create(&other).Error)
	otherEmp := models.Employee{UserID: other.ID, FirstName: "Other", LastName: "User"}
	require.NoError(t, db.Create(&otherEmp).Error)

	r := setupDocumentRouter(db, other.ID)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/documents/%d/download", doc.ID), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
