// internal/controller/file_controller.go
package controller

import (
	"net/http"
	"storage-app/internal/middleware"
	"storage-app/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FileController struct {
	db *gorm.DB
}

func NewFileController(db *gorm.DB) *FileController {
	return &FileController{db: db}
}

// GET /files
func (f *FileController) ListFiles(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var files []model.File
	f.db.Joins("JOIN file_users fu ON fu.file_id = files.id").
		Where("fu.user_id = ?", user.ID).
		Preload("Shares").
		Find(&files)
	c.JSON(http.StatusOK, gin.H{"files": files})
}

// POST /files
func (f *FileController) CreateFile(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var payload struct {
		Name string `json:"name" binding:"required"`
		Hash string `json:"hash" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	file := model.File{
		Name:      payload.Name,
		Hash:      payload.Hash,
		CreatorID: user.ID,
	}
	if err := f.db.Create(&file).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create file"})
		return
	}

	// link file to creator
	f.db.Model(&file).Association("Users").Append(user)
	c.JSON(http.StatusOK, gin.H{"file": file})
}

// POST /files/:id/share
func (f *FileController) ShareFile(c *gin.Context) {
	fileID := c.Param("id")

	var payload struct {
		UserID  *uint `json:"user_id"`
		GroupID *uint `json:"group_id"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	var file model.File
	if err := f.db.First(&file, fileID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	share := model.Share{
		FileID:  file.ID,
		UserID:  payload.UserID,
		GroupID: payload.GroupID,
	}
	if err := f.db.Create(&share).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create share"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "file shared", "share": share})
}
