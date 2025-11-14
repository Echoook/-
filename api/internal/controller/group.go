package controller

import (
	"net/http"
	"storage-app/internal/middleware"
	"storage-app/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GroupController struct {
	db *gorm.DB
}

func NewGroupController(db *gorm.DB) *GroupController {
	return &GroupController{db: db}
}

// POST /groups
func (g *GroupController) CreateGroup(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var payload struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	group := model.Group{Name: payload.Name, OwnerID: user.ID}
	if err := g.db.Create(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create group"})
		return
	}
	g.db.Model(&group).Association("Members").Append(user)
	c.JSON(http.StatusOK, gin.H{"group": group})
}

// POST /groups/:id/add
func (g *GroupController) AddMember(c *gin.Context) {
	groupID := c.Param("id")
	var payload struct {
		UserID uint `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	var group model.Group
	if err := g.db.First(&group, groupID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}

	var user model.User
	if err := g.db.First(&user, payload.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	g.db.Model(&group).Association("Members").Append(&user)
	c.JSON(http.StatusOK, gin.H{"message": "user added"})
}
