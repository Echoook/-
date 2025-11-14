package middleware

import (
	"net/http"

	"storage-app/internal/model"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ctxKey string

const userContextKey ctxKey = "current_user"

// RequireAuth returns a middleware that ensures session contains user_id,
// loads the user from DB and injects the *model.User into gin.Context.
func RequireAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		v := session.Get("user_id")
		if v == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		uid, ok := v.(uint)
		if !ok {
			// session might store numeric types differently — handle int -> uint
			if i, ok2 := v.(int); ok2 {
				uid = uint(i)
			} else if i64, ok3 := v.(int64); ok3 {
				uid = uint(i64)
			} else {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
				return
			}
		}

		var user model.User
		if err := db.First(&user, uid).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}

		// inject user into context for handlers
		c.Set(string(userContextKey), &user)
		c.Next()
	}
}

// CurrentUser retrieves *model.User from gin.Context or nil if not present.
func CurrentUser(c *gin.Context) *model.User {
	if v, ok := c.Get(string(userContextKey)); ok {
		if u, ok2 := v.(*model.User); ok2 {
			return u
		}
	}
	return nil
}
