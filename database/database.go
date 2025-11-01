package database

import (
    "log"
    "github.com/example/article_service/models"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

var DB *gorm.DB

func Connect(dsn string) {
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect database: %v", err)
    }

    // Auto migrate
    err = db.AutoMigrate(&models.Post{})
    if err != nil {
        log.Fatalf("auto migrate failed: %v", err)
    }

    DB = db
}
