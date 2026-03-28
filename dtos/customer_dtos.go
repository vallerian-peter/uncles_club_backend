package dtos

import (
	"time"

	"github.com/Uncles_Club_Backend/models"
)

type CustomerCreateDTO struct {
	FirstName string `json:"first_name" binding:"required,min:2,max:100"`
	LastName  string `json:"last_name" binding:"required,min:2,max:100"`
	Email     string `json:"email" binding:"required,email"`
	Phone     string `json:"phone" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
	Status    string `json:"status" binding:"required"`
	Password  string `json:"password" binding:"required,min:8"`
}

type CustomerUpdateDTO struct {
	FirstName string `json:"first_name" binding:"required,min:2,max:100"`
	LastName  string `json:"last_name" binding:"required,min:2,max:100"`
	Email     string `json:"email" binding:"required,email"`
	Phone     string `json:"phone" binding:"required"`
	UserID    string `json:"user_id" binding:"required"`
	Status    string `json:"status" binding:"required"`
	Sex       string `json:"sex,omitempty"`
}

// CustomerResponseDTO is the JSON shape returned to the frontend (no nested User / password).
type CustomerResponseDTO struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"CreatedAt"`
	UpdatedAt time.Time  `json:"UpdatedAt"`
	DeletedAt *time.Time `json:"DeletedAt,omitempty"`
	FirstName string     `json:"first_name"`
	LastName  string     `json:"last_name"`
	Email     string     `json:"email"`
	Phone     string     `json:"phone"`
	UserID    uint       `json:"user_id"`
	Status    string     `json:"status"`
	Sex       string     `json:"sex"`
}

// MapCustomerToResponseDTO maps a Customer model to the API response.
func MapCustomerToResponseDTO(c *models.Customer) CustomerResponseDTO {
	out := CustomerResponseDTO{
		ID:        c.ID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Email:     c.Email,
		Phone:     c.Phone,
		UserID:    c.UserID,
		Status:    c.Status,
		Sex:       c.Sex,
	}
	if c.DeletedAt.Valid {
		t := c.DeletedAt.Time
		out.DeletedAt = &t
	}
	if out.Sex == "" {
		out.Sex = "male"
	}
	return out
}

// MapCustomersToResponseDTOs maps a slice of customers.
func MapCustomersToResponseDTOs(customers []models.Customer) []CustomerResponseDTO {
	out := make([]CustomerResponseDTO, len(customers))
	for i := range customers {
		out[i] = MapCustomerToResponseDTO(&customers[i])
	}
	return out
}
