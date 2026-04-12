package controllers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"unicode"

	"github.com/Uncles_Club_Backend/dtos"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
	"github.com/Uncles_Club_Backend/utils"
	"golang.org/x/crypto/bcrypt"
)

func LoginUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	var loginUserRequestDTO dtos.LoginUserRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&loginUserRequestDTO); err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request payload",
		})
		return
	}

	if loginUserRequestDTO.Email == "" || loginUserRequestDTO.Password == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email and password are required",
		})
		return
	}

	// Same normalization as user/customer create (stored lowercase + trimmed).
	email := utils.ToLowerEmail(loginUserRequestDTO.Email)
	if email == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Email and password are required",
		})
		return
	}

	if !isValidEmail(email) {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid email format",
		})
		return
	}

	if len(loginUserRequestDTO.Password) < 8 {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Password must be at least 8 characters long",
		})
		return
	} else if !containsSpecialCharacter(loginUserRequestDTO.Password) {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Password must contain at least one special character",
		})
		return
	} else if !containsNumber(loginUserRequestDTO.Password) {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Password must contain at least one number",
		})
		return
	}

	user := models.User{}
	db := initializers.DB

	db.Where("email = ?", email).First(&user)

	if user.ID == 0 {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User not found",
		})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginUserRequestDTO.Password)) != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid email or password",
		})
		return
	}

	if user.Status == "inactive" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "User is inactive, Please contact support",
		})
		return
	}

	token, err := utils.JwtGenerator(user.ID, user.Role, user.Email, user.FirstName)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to generate token",
		})
		return
	}

	json.NewEncoder(w).Encode(
		dtos.LoginResponseDTO{
			Token: token,
			User:  dtos.MapUserToResponseDTO(&user),
		},
	)
}

// Helper functions for password validation
func containsSpecialCharacter(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func containsNumber(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func isValidEmail(email string) bool {
	// Regular expression for validating email format
	const emailRegex = `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(emailRegex)
	return re.MatchString(email)
}

func RegisterCustomer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Error:   "Method not allowed",
			Success: false,
		})
		return
	}
}
