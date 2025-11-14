// cmd/api/main.go
package main

import (
	"log"
	"net/http"
	"os"

	"storage-app/bootstrap"
	"storage-app/internal/model"
	"storage-app/internal/router"
)

func main() {
	db := bootstrap.InitMySQL()

	err := db.AutoMigrate(
		&model.User{}, &model.Group{}, &model.Device{}, &model.DevicePath{},
		&model.File{}, &model.Share{}, &model.Invite{},
	)

	if err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Println("✅ Automigrations complete")

	bootstrap.InitRootUser(db)

	r := router.SetupRouter(db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Starting server on :%s ...", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
