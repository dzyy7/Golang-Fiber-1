package config

import (
    "fmt"
    "os"
    "latihan-fiber-gemini/models"

    "github.com/joho/godotenv" // Import library-nya
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
    err := godotenv.Load()
    if err != nil {
        panic("Gagal memuat file .env")
    }

    host := os.Getenv("DB_HOST")
    user := os.Getenv("DB_USER")
    password := os.Getenv("DB_PASSWORD")
    dbname := os.Getenv("DB_NAME")
    port := os.Getenv("DB_PORT")

    dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", 
        host, user, password, dbname, port)

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("Gagal Koneksi ke Database")
    }

    fmt.Println("Koneksi Database Berhasil (via .env)")
    db.AutoMigrate(&models.Buku{})
    DB = db
}