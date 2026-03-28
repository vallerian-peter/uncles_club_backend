package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`
	Email     string `gorm:"unique;not null" json:"email"`
	Phone     string `gorm:"unique;not null" json:"phone"`
	Role      string `gorm:"default:staff;not null" json:"role"`
	Status    string `gorm:"default:active;not null" json:"status"`
	Password  string `gorm:"not null" json:"password"`
}
