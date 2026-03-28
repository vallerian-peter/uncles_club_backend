package initializers

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectToDB() {
	dsn := "host="+ os.Getenv("DB_HOST") +" user="+ os.Getenv("DB_USERNAME") +" password="+ os.Getenv("DB_PASSWORD") +" dbname="+ os.Getenv("DB_NAME") +" port="+ os.Getenv("DB_PORT") +" sslmode="+ os.Getenv("DB_SSL_MODE") + " TimeZone=" + os.Getenv("TIMEZONE")

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}
	DB = db
	fmt.Println("Connected to database successfully")
}
