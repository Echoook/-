// internal/controller/auth.go
package controller

import (
	"net/http"

	"storage-app/internal/model"
	"storage-app/internal/utility"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuthController holds DB and implements Login/Logout.
type AuthController struct {
	db *gorm.DB
}

func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{db: db}
}

// Login expects JSON: { "username":"...", "password":"..." }
// On success sets session "user_id" and returns 200 with user info (without password).
func (a *AuthController) Login(c *gin.Context) {
	var payload struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	var user model.User
	if err := a.db.Where("username = ?", payload.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// compare the provided password with stored hash in user.Password
	if !utility.CheckPasswordHash(user.Password, payload.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	session := sessions.Default(c)
	// store as uint; gin-contrib/sessions will encode it
	session.Set("user_id", user.ID)
	// optional: set session options by calling session.Options in router
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save session"})
		return
	}

	// remove password from response
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// Logout removes user_id from session.
func (a *AuthController) Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Delete("user_id")
	if err := session.Save(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear session"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
