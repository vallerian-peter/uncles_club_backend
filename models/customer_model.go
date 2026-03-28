package models

import "gorm.io/gorm"

type Customer struct {
	gorm.Model
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`
	Sex       string `gorm:"type:varchar(10);default:male;not null" json:"sex"`
	Email     string `gorm:"unique;not null" json:"email"`
	Phone     string `gorm:"not null" json:"phone"`
	UserID    uint   `gorm:"not null;index" json:"user_id"` // FK -> User.ID
	User      User   `gorm:"foreignKey:UserID" json:"user"`
	Status    string `gorm:"default:active;not null" json:"status"`
}
