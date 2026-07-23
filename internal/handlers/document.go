package handlers

import (
	"mime"
	"net/http"
	"path/filepath"

	"employee-portal/internal/middleware"
	"employee-portal/internal/models"
	"employee-portal/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DocumentHandler struct {
	db      *gorm.DB
	storage storage.StorageProvider
}

func NewDocumentHandler(db *gorm.DB, sp storage.StorageProvider) *DocumentHandler {
	return &DocumentHandler{db: db, storage: sp}
}

// GetDocuments godoc
// @Summary     List own documents
// @Tags        documents
// @Produce     json
// @Security    BearerAuth
// @Success     200 {array}  models.Document
// @Failure     401 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /documents [get]
func (h *DocumentHandler) GetDocuments(c *gin.Context) {
	userID := c.GetUint(middleware.ContextKeyUserID)

	var emp models.Employee
	if err := h.db.Where("user_id = ?", userID).First(&emp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
		return
	}

	var docs []models.Document
	if err := h.db.Where("employee_id = ?", emp.ID).Find(&docs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch documents"})
		return
	}

	c.JSON(http.StatusOK, docs)
}

// DownloadDocument godoc
// @Summary     Download a document
// @Tags        documents
// @Security    BearerAuth
// @Param       id path int true "Document ID"
// @Success     200 {file}   binary
// @Failure     401 {object} map[string]string
// @Failure     403 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /documents/{id}/download [get]
func (h *DocumentHandler) DownloadDocument(c *gin.Context) {
	userID := c.GetUint(middleware.ContextKeyUserID)

	var emp models.Employee
	if err := h.db.Where("user_id = ?", userID).First(&emp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
		return
	}

	var doc models.Document
	if err := h.db.First(&doc, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
		return
	}

	if doc.EmployeeID != emp.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	rc, err := h.storage.Read(doc.StoragePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read file"})
		return
	}
	defer rc.Close()

	ct := mime.TypeByExtension(filepath.Ext(doc.FileName))
	if ct == "" {
		ct = "application/octet-stream"
	}

	c.Header("Content-Disposition", `attachment; filename="`+doc.FileName+`"`)
	c.DataFromReader(http.StatusOK, -1, ct, rc, nil)
}
