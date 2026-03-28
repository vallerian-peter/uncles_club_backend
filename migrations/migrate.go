package migrations

import (
	"fmt"
	"log"
	
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func RunMigrations() {
	fmt.Println("Running migrations...")

	err := initializers.DB.AutoMigrate(
		&models.User{},
		&models.Customer{},
		&models.Event{},
		&models.EventTicketTier{},
		&models.Ticket{},

		// others models
	)

	if err != nil {
		log.Fatal("Error occurred while running migrations:", err)
	}

	log.Println("Migrations completed successfully.")
}