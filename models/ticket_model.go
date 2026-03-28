package models

import (
	"gorm.io/gorm"
	"time"
)

type TicketStatus string

const (
	TicketStatusActive     TicketStatus = "active"
	TicketStatusInactive   TicketStatus = "inactive"
	TicketStatusFailed     TicketStatus = "failed"
)

type Ticket struct {
	gorm.Model
	TicketCode  		string 			`gorm:"unique;not null" json:"ticket_code"`
	Signature  			string 			`gorm:"unique;not null" json:"signature"`
	QRCodeData  		string 			`gorm:"not null" json:"qr_code_data"` // ticketID.HMAC-SHA256(ticketID)hex
	QRCodeURL  			*string  		`json:"qr_code_url"`
	EventID            uint            `gorm:"not null" json:"event_id"`
	Event              Event           `gorm:"foreignKey:EventID" json:"event"`
	EventTicketTierID  uint            `gorm:"not null" json:"event_ticket_tier_id"`
	EventTicketTier    EventTicketTier `gorm:"foreignKey:EventTicketTierID" json:"event_ticket_tier"`
	CustomerID         uint            `gorm:"not null" json:"customer_id"`
	Customer 			Customer 		`gorm:"foreignKey:CustomerID" json:"customer"`
	// nil until the ticket is scanned / used at the gate
	UsedAt *time.Time `json:"used_at,omitempty"`
	Status 				TicketStatus 	`gorm:"not null;default:active" json:"status"` // ticket status (e.g., active, inactive, failed)
}