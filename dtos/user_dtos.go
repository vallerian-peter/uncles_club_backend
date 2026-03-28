package dtos

import (
	"time"

	"github.com/Uncles_Club_Backend/models"
)

type CreateUserRequestDTO struct {
	FirstName string `json:"first_name" binding:"required,min=2,max=100"`
	LastName  string `json:"last_name" binding:"required,min=2,max=100"`
	Email     string `json:"email" binding:"required,email"`
	Phone     string `json:"phone" binding:"required"`
	Role      string `json:"role" binding:"required"`
	Status    string `json:"status" binding:"required"`
	Password  string `json:"password" binding:"required,min=8,max=100"`
	// Sex is used when creating customers (admin); optional elsewhere — normalized to male/female.
	Sex string `json:"sex,omitempty"`
}

type UpdateUserRequestDTO struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	Password  string `json:"password"`
}

type LoginUserRequestDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=100"`
}

// UserResponseDTO is the JSON shape returned to the frontend (timestamps use explicit CreatedAt / UpdatedAt keys).
type UserResponseDTO struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"CreatedAt"`
	UpdatedAt time.Time  `json:"UpdatedAt"`
	DeletedAt *time.Time `json:"DeletedAt,omitempty"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Email     string     `json:"email"`
	Phone     string     `json:"phone"`
	Role      string     `json:"role"`
	Status    string     `json:"status"`
}

// MapUserToResponseDTO maps a User model to the API response (no password field).
func MapUserToResponseDTO(u *models.User) UserResponseDTO {
	out := UserResponseDTO{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		Phone:     u.Phone,
		Role:      u.Role,
		Status:    u.Status,
	}
	if u.DeletedAt.Valid {
		t := u.DeletedAt.Time
		out.DeletedAt = &t
	}
	return out
}

// MapUsersToResponseDTOs maps a slice of users (e.g. after clearing passwords in-place).
func MapUsersToResponseDTOs(users []models.User) []UserResponseDTO {
	out := make([]UserResponseDTO, len(users))
	for i := range users {
		out[i] = MapUserToResponseDTO(&users[i])
	}
	return out
}

type LoginResponseDTO struct {
	Token string          `json:"access_token"`
	User  UserResponseDTO `json:"user"`
}
