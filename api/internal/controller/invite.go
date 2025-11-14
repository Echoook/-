// internal/controller/invite_controller.go
package controller

import (
	"net/http"
	"storage-app/internal/middleware"
	"storage-app/internal/model"
	"storage-app/internal/utility"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InviteController struct {
	db *gorm.DB
}

func NewInviteController(db *gorm.DB) *InviteController {
	return &InviteController{db: db}
}

// POST /invite/create
func (i *InviteController) CreateInvite(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// generate random preshared password
	token, err := utility.GenerateRandomHex(16)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate invite token"})
		return
	}

	invite := model.Invite{
		PresharedPassword: token,
		CreatedByID:       user.ID,
	}
	if err := i.db.Create(&invite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create invite"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"invite": invite})
}

// POST /invite/accept/:preshared
func (i *InviteController) AcceptInvite(c *gin.Context) {
	preshared := c.Param("preshared")

	var payload struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	var invite model.Invite
	if err := i.db.Where("preshared_password = ?", preshared).First(&invite).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "invite not found"})
		return
	}
	if invite.UsedByID != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invite already used"})
		return
	}

	hash, err := utility.HashPassword(payload.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	newUser := model.User{
		Username: payload.Username,
		Password: hash,
	}
	if err := i.db.Create(&newUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	invite.UsedByID = &newUser.ID
	i.db.Save(&invite)

	c.JSON(http.StatusOK, gin.H{"user": newUser})
}
