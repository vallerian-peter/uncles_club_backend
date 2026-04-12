package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Uncles_Club_Backend/controllers"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/middleware"
	"github.com/Uncles_Club_Backend/migrations"
	"github.com/gorilla/mux"
)

func init() {
	// Step 1: Load environment variables first
	initializers.LoadEnvVariables()

	// Step 2: Connect to database
	initializers.ConnectToDB()

	// Step 3: Run database migrations
	migrations.RunMigrations()
}

func main() {
	fmt.Println("Welcome to Uncles Club Backend API!")
	fmt.Println("Starting server...")

	router := mux.NewRouter()
	router.Use(middleware.AccessLog)

	v1 := router.PathPrefix("/api/v1").Subrouter()

	// Step 3: Auth routes
	v1.HandleFunc("/auth/login", controllers.LoginUser).Methods("POST")

	// Customers (AUTH REGISTER)
	v1.HandleFunc("/auth/register", controllers.RegisterCustomer).Methods("POST")

	// User routes
	v1.HandleFunc("/users", controllers.GetUsers).Methods("GET")           // Get all users
	v1.HandleFunc("/users/{id}", controllers.GetUser).Methods("GET")       // Get single user by ID (note: {id} not :id)
	v1.HandleFunc("/users", controllers.CreateUser).Methods("POST")        // Create new user
	v1.HandleFunc("/users/{id}", controllers.UpdateUser).Methods("PUT")    // Update user by ID
	v1.HandleFunc("/users/{id}", controllers.DeleteUser).Methods("DELETE") // Delete user by ID

	// Customer routes
	v1.HandleFunc("/customers", controllers.GetCustomers).Methods("GET")           // Get all customers
	v1.HandleFunc("/customers/{id}", controllers.GetCustomer).Methods("GET")       // Get single customer by ID
	v1.HandleFunc("/customers", controllers.CreateCustomer).Methods("POST")        // Create new customer
	v1.HandleFunc("/customers/{id}", controllers.UpdateCustomer).Methods("PUT")    // Update customer by ID
	v1.HandleFunc("/customers/{id}", controllers.DeleteCustomer).Methods("DELETE") // Delete customer by ID

	// Event routes (tiers route first to avoid /events/{id} matching "tiers")
	v1.HandleFunc("/events", controllers.GetEvents).Methods("GET")
	v1.HandleFunc("/events", controllers.CreateEvent).Methods("POST")
	v1.HandleFunc("/events/tiers/{id}", controllers.DeleteEventTier).Methods("DELETE") // Delete single tier by ID
	v1.HandleFunc("/events/{id}", controllers.GetEvent).Methods("GET")
	v1.HandleFunc("/events/{id}", controllers.UpdateEvent).Methods("PUT")
	v1.HandleFunc("/events/{id}", controllers.DeleteEvent).Methods("DELETE")

	// Tickets (admin: list, issue, gate verify — verify routes require Bearer JWT + role)
	v1.HandleFunc("/tickets/verify-code", controllers.VerifyTicketByCode).Methods("POST")
	v1.HandleFunc("/tickets/verify-qr", controllers.VerifyTicketQR).Methods("POST")
	v1.HandleFunc("/tickets", controllers.GetTickets).Methods("GET")
	v1.HandleFunc("/tickets", controllers.CreateTicket).Methods("POST")

	// Step 4: Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000" // Default port
	}

	// Step 5: Start the HTTP server
	fmt.Printf("Server is running on http://localhost:%s\n", port)
	fmt.Printf("API endpoints available at http://localhost:%s/api/v1\n", port)
	fmt.Println("HTTP access log: METHOD path status duration (client) — sign-in uses POST /api/v1/auth/login")
	log.Fatal(http.ListenAndServe(":"+port, router))
}
