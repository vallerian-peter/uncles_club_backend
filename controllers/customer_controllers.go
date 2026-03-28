package controllers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Uncles_Club_Backend/dtos"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
	"github.com/Uncles_Club_Backend/utils"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func GetCustomers(w http.ResponseWriter, r *http.Request) {
	// Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Logic to retrieve all customers
	var customers []models.Customer
	db := initializers.DB

	// fetch customers from the DB
	result := db.Find(&customers)
	err := result.Error

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch customers",
		})
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapCustomersToResponseDTOs(customers),
		Message: "Customers fetched successfully",
	})
}


func CreateCustomer(w http.ResponseWriter, r *http.Request) {
	// initialize the json
	w.Header().Set("Content-Type", "application/json")

	// check if the method is correct
	if http.MethodPost != r.Method {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// create a variable DTO
	var createCustomerRequestDTO dtos.CreateUserRequestDTO

	// map the request to the created DTO variable 
	err := json.NewDecoder(r.Body).Decode(&createCustomerRequestDTO)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to parse request body",
		})
		return
	}


	// Step 5: Basic validation - check if required fields are provided
	if createCustomerRequestDTO.FirstName == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "First name is required",
		})
		return
	}

	if createCustomerRequestDTO.LastName == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Last name is required",
		})
		return
	}

	if createCustomerRequestDTO.Email == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email is required",
		})
		return
	}

	if createCustomerRequestDTO.Phone == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Phone is required",
		})
		return
	}

	if createCustomerRequestDTO.Password == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Password is required",
		})
		return
	}

	sexInput := strings.ToLower(strings.TrimSpace(createCustomerRequestDTO.Sex))
	if sexInput == "" {
		sexInput = "male"
	}
	if sexInput != "male" && sexInput != "female" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Sex must be male or female",
		})
		return
	}

	// Normalize: firstName/lastName = capitalize first letter, email = lowercase
	firstName := utils.CapitalizeFirst(createCustomerRequestDTO.FirstName)
	lastName := utils.CapitalizeFirst(createCustomerRequestDTO.LastName)
	email := utils.ToLowerEmail(createCustomerRequestDTO.Email)

	// check if email already taken (First returns nil error when record FOUND)
	var existingUserCustomer = &models.User{}
	db := initializers.DB

	result := db.Where("email = ?", email).First(&existingUserCustomer)
	if result.Error == nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email is already taken",
		})
		return
	}

	// check if phone already taken
	result = db.Where("phone = ?", createCustomerRequestDTO.Phone).First(&existingUserCustomer)
	if result.Error == nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Phone is already taken",
		})
		return
	}

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(createCustomerRequestDTO.Password), bcrypt.DefaultCost)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to hash password",
		})
		return
	}

	var createCustomerVariable models.Customer

	// create User and Customer in a transaction (rollback if either fails)
	err = db.Transaction(func(tx *gorm.DB) error {
		createUser := models.User{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			Phone:     createCustomerRequestDTO.Phone,
			Role:      "customer",
			Password:  string(hashedPassword),
		}

		if err := tx.Create(&createUser).Error; err != nil {
			return err
		}

		createCustomer := models.Customer{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
			Phone:     createCustomerRequestDTO.Phone,
			Sex:       sexInput,
			UserID:    createUser.ID, // GORM populates ID after Create
			Status:    "active",      // default status
		}
		
		createCustomerVariable = createCustomer

		return tx.Create(&createCustomer).Error
	})

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to create customer: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapCustomerToResponseDTO(&createCustomerVariable),
		Message: "User/Customer created successfully",
	})
}

func GetCustomer(w http.ResponseWriter, r *http.Request) {
	// initialize json
	w.Header().Set("Content-Type", "application/json")

	// check if the request method is GET
	if r.Method != http.MethodGet {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Get Customer ID passed
	vars := mux.Vars(r)
	customerID := vars["id"]

	// Step 4: Validate that customer ID is provided
	if customerID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Customer ID is required",
		})
		return
	}

	// initilialize DB
	db := initializers.DB

	// get the customer details
	var customer models.Customer
	result := db.Where("id = ?", customerID).First(&customer)

	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Customer not found",
		})
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapCustomerToResponseDTO(&customer),
		Message: "Customer retrieved successfully",
	})
}

func UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	// initialize JSON
	w.Header().Set("Content-Type", "application/json")

	// check if the request method is PUT
	if r.Method != http.MethodPut {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Get Customer ID passed
	vars := mux.Vars(r)
	customerID := vars["id"]

	// check if the customerID passed
	if customerID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Customer ID is required",
		})
		return
	}

	var requestDTO dtos.CustomerUpdateDTO
	err := json.NewDecoder(r.Body).Decode(&requestDTO)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid JSON format: " + err.Error(),
		})
		return
	}

	// initialize DB
	db := initializers.DB

	// Step 7: Check if customer & user exists
	var user models.User
	var customer models.Customer

	result := db.Where("id = ?", customerID).First(&customer)
	result2 := db.Where("id = ?", customer.UserID).First(&user)

	if result.Error != nil || result2.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Customer or User not found",
		})
		return
	}

	// Step 8: Check email uniqueness if email is being updated
	if requestDTO.Email != "" {
		emailNormalized := utils.ToLowerEmail(requestDTO.Email)
		if emailNormalized != customer.Email {
			var existingCustomer models.Customer
			result := db.Where("email = ? AND id != ?", emailNormalized, customerID).First(&existingCustomer)
			if result.Error == nil {
				json.NewEncoder(w).Encode(dtos.ErrorResponse{
					Success: false,
					Error:   "Email already exists",
				})
				return
			}
			customer.Email = emailNormalized
		}
	}

	// Step 9: Check phone uniqueness if phone is being updated
	if requestDTO.Phone != "" && requestDTO.Phone != customer.Phone {
		var existingCustomer models.Customer
		result := db.Where("phone = ? AND id != ?", requestDTO.Phone, customerID).First(&existingCustomer)
		if result.Error == nil {
			json.NewEncoder(w).Encode(dtos.ErrorResponse{
				Success: false,
				Error:   "Phone number already exists",
			})
			return
		}
		customer.Phone = requestDTO.Phone
	}

	// Step 10: Update fields if provided (normalize: firstName/lastName = capitalize, email = lowercase)
	if requestDTO.FirstName != "" {
		customer.FirstName = utils.CapitalizeFirst(requestDTO.FirstName)
	}

	if requestDTO.LastName != "" {
		customer.LastName = utils.CapitalizeFirst(requestDTO.LastName)
	}

	if requestDTO.Status != "" {
		customer.Status = requestDTO.Status
	}

	if s := strings.ToLower(strings.TrimSpace(requestDTO.Sex)); s != "" {
		if s != "male" && s != "female" {
			json.NewEncoder(w).Encode(dtos.ErrorResponse{
				Success: false,
				Error:   "Sex must be male or female",
			})
			return
		}
		customer.Sex = s
	}

	// Step 10b: Copy same fields to the linked User (they share name, email, phone)
	// Otherwise login would use old email/phone from User table
	user.FirstName = customer.FirstName
	user.LastName = customer.LastName
	user.Email = customer.Email
	user.Phone = customer.Phone
	user.Status = customer.Status

	result = db.Save(&customer)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to update customer",
		})
		return
	}

	result2 = db.Save(&user)
	if result2.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to update user",
		})
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapCustomerToResponseDTO(&customer),
		Message: "Customer updated successfully",
	})
}

func DeleteCustomer(w http.ResponseWriter, r *http.Request) {
   // initialize json
   w.Header().Set("Content-Type", "application/json")

   // initialize DB
   db := initializers.DB

   // Check method if its DELETE
   if r.Method != http.MethodDelete {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Invalid request method",
	})
	return
   }

   // Get CustomerId if Passed
   vars := mux.Vars(r)
   customerID := vars["id"]

   // check if id passed
   if customerID == "" {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Customer ID is required",
	})
	return
   }

   // check if the user exists
   customer := &models.Customer{}
   result := db.Where("id = ?", customerID).First(&customer)

   if result.Error != nil {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Customer not found",
	})
	return
   }

   // find user
   user := &models.User{}
   result = db.Where("id = ?", customer.UserID).First(&user)

   if result.Error != nil {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Failed to find user associated with customer",
	})
	return
   }

   // delete user
   deleteUserResult := db.Delete(&user)

   if deleteUserResult.Error != nil {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Failed to delete user: " + deleteUserResult.Error.Error(),
	})
	return
   }

   result = db.Delete(&customer)

   if result.Error != nil {
	json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Error:   "Failed to delete customer: " + result.Error.Error(),
	})
	return
   }

   // Step 8: Check if any rows were actually deleted
   if result.RowsAffected == 0 {
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: false,
		Message: "Customer not found or already deleted",
	})
	return
   }

   // Step 9: Return success response
   json.NewEncoder(w).Encode(dtos.SuccessResponse{
	Success: true,
	Message: "Customer deleted successfully",
   })
}