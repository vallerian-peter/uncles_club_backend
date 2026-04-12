package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/Uncles_Club_Backend/dtos"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
	"github.com/Uncles_Club_Backend/utils"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	// Logic to get users
	var users []models.User
	db := initializers.DB

	// Fetch users from the database
	result := db.Find(&users)
	err := result.Error

	// Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch users",
		})
		return
	}

	for i := range users {
		users[i].Password = ""
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapUsersToResponseDTOs(users),
		Message: "Users fetched successfully",
	})
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	// Step 1: Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Check if the request method is POST
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Method not allowed. Use POST request",
		})
		return
	}

	// Step 3: Create a variable to hold the incoming request data (DTO)
	var requestDTO dtos.CreateUserRequestDTO

	// Step 4: Parse the JSON request body into our DTO
	// The request body contains the user data sent from the frontend
	err := json.NewDecoder(r.Body).Decode(&requestDTO)
	if err != nil {
		// If JSON parsing fails, return an error
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid JSON format: " + err.Error(),
		})
		return
	}

	// Step 5: Basic validation - check if required fields are provided
	if requestDTO.FirstName == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "First name is required",
		})
		return
	}

	if requestDTO.LastName == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Last name is required",
		})
		return
	}

	if requestDTO.Email == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email is required",
		})
		return
	}

	if requestDTO.Phone == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Phone is required",
		})
		return
	}

	if requestDTO.Password == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Password is required",
		})
		return
	}

	if !utils.IsValidRole(requestDTO.Role) {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid role. Must be one of: admin, staff, gatekeeper, customer",
		})
		return
	}

	// Normalize: firstName/lastName = capitalize first letter, email = lowercase
	firstName := utils.CapitalizeFirst(requestDTO.FirstName)
	lastName := utils.CapitalizeFirst(requestDTO.LastName)
	email := utils.ToLowerEmail(requestDTO.Email)

	// Step 6: Check if email already exists in database
	var existingUser models.User
	db := initializers.DB
	result := db.Where("email = ?", email).First(&existingUser)

	// If a user with this email is found, return an error
	if result.Error == nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email already exists",
		})
		return
	}

	// Step 7: Check if phone already exists in database
	result = db.Where("phone = ?", requestDTO.Phone).First(&existingUser)

	// If a user with this phone is found, return an error
	if result.Error == nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Phone number already exists",
		})
		return
	}

	// Step 8: Hash the password before saving to database
	// We NEVER store plain text passwords - always hash them!
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(requestDTO.Password), bcrypt.DefaultCost)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to hash password: " + err.Error(),
		})
		return
	}

	// Step 9: Create a User model from the DTO (use normalized values)
	newUser := models.User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     requestDTO.Phone,
		Role:      requestDTO.Role,
		Status:    requestDTO.Status,
		Password:  string(hashedPassword),
	}

	// Step 10: Save the user to the database
	result = db.Create(&newUser)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to create user: " + result.Error.Error(),
		})
		return
	}

	// Step 11: Success! Return the created user (without password, with explicit CreatedAt / UpdatedAt JSON fields)
	newUser.Password = ""

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapUserToResponseDTO(&newUser),
		Message: "User created successfully",
	})
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	// Step 1: Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Check if the request method is GET
	if r.Method != http.MethodGet {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid Method, Use GET",
		})
		return
	}

	// Step 3: Extract user ID from URL parameters
	vars := mux.Vars(r)
	userID := vars["id"]

	// Step 4: Validate that user ID is provided
	if userID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User ID is required",
		})
		return
	}

	// Step 5: Get database connection
	db := initializers.DB

	// Step 6: Query the database for the user
	var user models.User                              //create a user model to store the user data
	result := db.Where("id = ?", userID).First(&user) //query the database for the user with the given id

	// Step 7: Check if user was found
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User not found",
		})
		return
	}

	user.Password = ""

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapUserToResponseDTO(&user),
		Message: "User fetched successfully",
	})
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Step 1: Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Check if the request method is DELETE
	if r.Method != http.MethodDelete {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid Method, Use DELETE",
		})
		return
	}

	// Step 3: Extract user ID from URL parameters
	vars := mux.Vars(r)
	userID := vars["id"]

	// Step 4: Validate that user ID is provided
	if userID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User ID is required",
		})
		return
	}

	// Step 5: Get database connection
	db := initializers.DB

	// Step 6: Check if user exists before attempting to delete
	var user models.User
	result := db.Where("id = ?", userID).First(&user)

	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User not found",
		})
		return
	}

	// Step 7: Delete the user from the database
	result = db.Delete(&user)

	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to delete user: " + result.Error.Error(),
		})
		return
	}

	// Step 8: Check if any rows were actually deleted
	if result.RowsAffected == 0 {
		json.NewEncoder(w).Encode(dtos.SuccessResponse{
			Success: false,
			Message: "User not found or already deleted",
		})
		return
	}

	// Step 9: Return success response
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Message: "User deleted successfully",
	})
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Step 1: Set response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Check if the request method is PUT
	if r.Method != http.MethodPut {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid Method, Use PUT",
		})
		return
	}

	// Step 3: Extract user ID from URL parameters
	vars := mux.Vars(r)
	userID := vars["id"]

	// Step 4: Validate that user ID is provided
	if userID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User ID is required",
		})
		return
	}

	// Step 5: Parse the JSON request body into DTO
	var requestDTO dtos.UpdateUserRequestDTO
	err := json.NewDecoder(r.Body).Decode(&requestDTO)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid JSON format: " + err.Error(),
		})
		return
	}

	// Step 6: Get database connection
	db := initializers.DB

	// Step 7: Check if user exists
	var user models.User
	result := db.Where("id = ?", userID).First(&user)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User not found",
		})
		return
	}

	// Step 8: Check email uniqueness if email is being updated
	if requestDTO.Email != "" {
		emailNormalized := utils.ToLowerEmail(requestDTO.Email)
		if emailNormalized != user.Email {
			var existingUser models.User
			result := db.Where("email = ? AND id != ?", emailNormalized, userID).First(&existingUser)
			if result.Error == nil {
				json.NewEncoder(w).Encode(dtos.ErrorResponse{
					Success: false,
					Error:   "Email already exists",
				})
				return
			}
			user.Email = emailNormalized
		}
	}

	// Step 9: Check phone uniqueness if phone is being updated
	if requestDTO.Phone != "" && requestDTO.Phone != user.Phone {
		var existingUser models.User
		result := db.Where("phone = ? AND id != ?", requestDTO.Phone, userID).First(&existingUser)
		if result.Error == nil {
			json.NewEncoder(w).Encode(dtos.ErrorResponse{
				Success: false,
				Error:   "Phone number already exists",
			})
			return
		}
		user.Phone = requestDTO.Phone
	}

	// Step 10: Update fields if provided (normalize: firstName/lastName = capitalize)
	if requestDTO.FirstName != "" {
		user.FirstName = utils.CapitalizeFirst(requestDTO.FirstName)
	}

	if requestDTO.LastName != "" {
		user.LastName = utils.CapitalizeFirst(requestDTO.LastName)
	}

	if requestDTO.Role != "" {
		if !utils.IsValidRole(requestDTO.Role) {
			json.NewEncoder(w).Encode(dtos.ErrorResponse{
				Success: false,
				Error:   "Invalid role. Must be one of: admin, staff, gatekeeper, customer",
			})
			return
		}
		user.Role = requestDTO.Role
	}

	if requestDTO.Status != "" {
		user.Status = requestDTO.Status
	}

	// Step 10b: If user is a customer, sync Status to the linked Customer table
	if user.Role == "customer" && requestDTO.Status != "" {
		var linkedCustomer models.Customer
		if err := db.Where("user_id = ?", userID).First(&linkedCustomer).Error; err == nil {
			linkedCustomer.Status = user.Status
			if res := db.Save(&linkedCustomer); res.Error != nil {
				json.NewEncoder(w).Encode(dtos.ErrorResponse{
					Success: false,
					Error:   "Failed to update linked customer status",
				})
				return
			}
		}
	}

	// Step 11: Hash password if password is being updated
	if requestDTO.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(requestDTO.Password), bcrypt.DefaultCost)
		if err != nil {
			json.NewEncoder(w).Encode(dtos.ErrorResponse{
				Success: false,
				Error:   "Failed to hash password: " + err.Error(),
			})
			return
		}
		user.Password = string(hashedPassword)
	}

	// Step 12: Save the updated user to the database
	result = db.Save(&user)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to update user: " + result.Error.Error(),
		})
		return
	}

	user.Password = ""

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapUserToResponseDTO(&user),
		Message: "User updated successfully",
	})
}
