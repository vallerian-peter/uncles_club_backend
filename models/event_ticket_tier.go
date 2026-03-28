package models

import (
	"gorm.io/gorm"
)

type EventTierStatus string

const (
	EventTierStatusActive    EventTierStatus = "active"
	EventTierStatusInactive  EventTierStatus = "inactive"
	EventTierStatusFull      EventTierStatus = "full"
	EventTierStatusNotFull   EventTierStatus = "notFull"
)

type EventTicketTier struct {
	gorm.Model
	EventID		    uint             `gorm:"not null" json:"event_id"`
	Event       	Event        	 `gorm:"foreignKey:EventID" json:"event"`
	CategoryName    string       	 `gorm:"not null" json:"category_name"` // VIP, Regular, VVIP
	Price       	float64      	 `gorm:"not null" json:"price"`
	Capacity    	*int         	 `gorm:"default:0" json:"capacity"` // how many seats for this type
	Description 	*string      	 `json:"description"`
	Status          EventTierStatus  `gorm:"type:varchar(20);default:'notFull';not null" json:"status"`
}
