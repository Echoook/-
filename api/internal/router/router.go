package router

import (
	"net/http"
	"storage-app/internal/controller"
	"storage-app/internal/middleware"

	_ "storage-app/docs"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// SetupRouter sets up routes and middleware. Updated to pass db into RequireAuth.
func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	store := cookie.NewStore([]byte("super-secret-key"))
	// tighten cookie options
	store.Options(sessions.Options{
		MaxAge:   60 * 60 * 24 * 7, // 1 week
		HttpOnly: true,
		Secure:   false, // set to true in production (when using HTTPS)
		SameSite: http.SameSiteLaxMode,
	})
	r.Use(sessions.Sessions("mysession", store))

	// Controllers
	authController := controller.NewAuthController(db)
	inviteController := controller.NewInviteController(db)
	fileController := controller.NewFileController(db)
	groupController := controller.NewGroupController(db)
	userController := controller.NewUserController(db)

	r.POST("/register", userController.Register)
	r.GET("/me", middleware.RequireAuth(db), userController.Me)

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Public routes
	r.POST("/login", authController.Login)
	r.GET("/logout", authController.Logout)
	r.POST("/invite/accept/:preshared", inviteController.AcceptInvite)

	// Protected routes

	authGroup := r.Group("/")
	authGroup.Use(middleware.RequireAuth(db))
	{
		authGroup.POST("/invite/create", inviteController.CreateInvite)
		authGroup.GET("/files", fileController.ListFiles)
		authGroup.POST("/files", fileController.CreateFile)
		authGroup.POST("/files/:id/share", fileController.ShareFile)
		authGroup.POST("/groups", groupController.CreateGroup)
		authGroup.POST("/groups/:id/add", groupController.AddMember)
	}

	return r
}
