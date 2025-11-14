// bootstrap/mysql.go
package bootstrap

import (
	"fmt"
	"log"
	"os"
	"storage-app/internal/model"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitMySQL() *gorm.DB {
	user := os.Getenv("MYSQL_USER")
	pass := os.Getenv("MYSQL_PASSWORD")
	host := os.Getenv("MYSQL_HOST")
	port := os.Getenv("MYSQL_PORT")
	name := os.Getenv("MYSQL_DATABASE")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		user, pass, host, port, name,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Failed to connect to DB: %v", err)
	}

	log.Println("✅ MySQL connected")
	return db
}

func InitRootUser(db *gorm.DB) {
	if strings.ToLower(os.Getenv("API_ROOT_ENABLED")) != "true" {
		log.Println("ℹ️ API_ROOT_ENABLED is FALSE, skipping root user bootstrap")
		return
	}

	apiRootUser := os.Getenv("API_ROOT_USER")
	apiRootPass := os.Getenv("API_ROOT_PASS")
	if apiRootUser == "" || apiRootPass == "" {
		log.Println("⚠️ API_ROOT_USER or API_ROOT_PASS not set, skipping root user creation")
		return
	}

	var existing model.User
	if err := db.Where("username = ?", apiRootUser).First(&existing).Error; err == gorm.ErrRecordNotFound {
		hashedPass, _ := bcrypt.GenerateFromPassword([]byte(apiRootPass), bcrypt.DefaultCost)
		root := model.User{
			Username: apiRootUser,
			Password: string(hashedPass),
		}
		if err := db.Create(&root).Error; err != nil {
			log.Fatalf("failed to create root user: %v", err)
		}
		log.Printf("✅ Root user '%s' created\n", apiRootUser)
	} else {
		log.Printf("ℹ️ Root user '%s' already exists\n", apiRootUser)
	}
}
