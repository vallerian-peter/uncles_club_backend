package models

import (
	"time"
	"gorm.io/gorm"
)

type EventStatus string

const (
	Upcoming  EventStatus = "upcoming"
	Ongoing   EventStatus = "ongoing"
	Completed EventStatus = "completed"
	Canceled  EventStatus = "canceled"
	Full      EventStatus = "full"
)

type Event struct {
	gorm.Model
	Title             string            `gorm:"not null" json:"title"`
	Description       string            `gorm:"not null" json:"description"`
	Location          *string           `json:"location"`
	StartTime         time.Time         `gorm:"not null;index" json:"start_time"`
	EndTime           *time.Time        `json:"end_time"`
	Capacity          *int              `gorm:"default:0" json:"capacity"`
	Status            EventStatus       `gorm:"type:varchar(20);default:'upcoming';not null" json:"status"`
	CreatedByID       uint              `gorm:"not null;index" json:"created_by_id"`
	CreatedBy         User              `gorm:"foreignKey:CreatedByID" json:"created_by"`
	EventTicketTiers  []EventTicketTier `gorm:"foreignKey:EventID" json:"event_ticket_tiers"`
}