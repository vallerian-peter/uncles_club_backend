package dtos

import (
	"time"

	"github.com/Uncles_Club_Backend/models"
)

// TicketCreateDTO is the JSON body for POST /tickets.
// Only these IDs are sent by the client; codes and QR payload are generated on the server.
type TicketCreateDTO struct {
	EventID           uint `json:"event_id"`
	EventTicketTierID uint `json:"event_ticket_tier_id"`
	CustomerID        uint `json:"customer_id"`
}

// TicketVerifyQRRequestDTO is the JSON body for POST /tickets/verify-qr.
type TicketVerifyQRRequestDTO struct {
	QRCodeData string `json:"qr_code_data"`
}

// TicketVerifyCodeRequestDTO is the JSON body for POST /tickets/verify-code.
type TicketVerifyCodeRequestDTO struct {
	TicketCode string `json:"ticket_code"`
}

// ─── Response DTOs (timestamps use CreatedAt / UpdatedAt / DeletedAt like users & customers) ───

// TicketItemDTO is the public JSON shape for GET /tickets and POST /tickets responses.
type TicketItemDTO struct {
	ID                uint                      `json:"id"`
	CreatedAt         time.Time                 `json:"CreatedAt"`
	UpdatedAt         time.Time                 `json:"UpdatedAt"`
	DeletedAt         *time.Time                `json:"DeletedAt,omitempty"`
	TicketCode        string                    `json:"ticket_code"`
	Signature         string                    `json:"signature"`
	QRCodeData        string                    `json:"qr_code_data"`
	EventID           uint                      `json:"event_id"`
	EventTicketTierID uint                      `json:"event_ticket_tier_id"`
	CustomerID        uint                      `json:"customer_id"`
	UsedAt            *time.Time                `json:"used_at,omitempty"`
	Status            string                    `json:"status"`
	Event             *TicketEventSummaryDTO    `json:"event,omitempty"`
	EventTicketTier   *TicketTierSummaryDTO     `json:"event_ticket_tier,omitempty"`
	Customer          *TicketCustomerSummaryDTO `json:"customer,omitempty"`
}

// TicketEventSummaryDTO avoids nesting full models (no created_by recursion).
type TicketEventSummaryDTO struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
}

// TicketTierSummaryDTO aligns with models.EventTicketTier fields exposed to clients.
type TicketTierSummaryDTO struct {
	ID           uint    `json:"id"`
	EventID      uint    `json:"event_id"`
	CategoryName string  `json:"category_name"`
	Price        float64 `json:"price"`
	Status       string  `json:"status"`
}

// TicketCustomerSummaryDTO aligns with models.Customer display fields.
type TicketCustomerSummaryDTO struct {
	ID        uint   `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

// MapTicketToItemDTO maps a preloaded models.Ticket to TicketItemDTO.
func MapTicketToItemDTO(t *models.Ticket) TicketItemDTO {
	out := TicketItemDTO{
		ID:                t.ID,
		CreatedAt:         t.CreatedAt,
		UpdatedAt:         t.UpdatedAt,
		TicketCode:        t.TicketCode,
		Signature:         t.Signature,
		QRCodeData:        t.QRCodeData,
		EventID:           t.EventID,
		EventTicketTierID: t.EventTicketTierID,
		CustomerID:        t.CustomerID,
		UsedAt:            t.UsedAt,
		Status:            string(t.Status),
	}
	if t.DeletedAt.Valid {
		ts := t.DeletedAt.Time
		out.DeletedAt = &ts
	}
	if t.Event.ID != 0 {
		out.Event = &TicketEventSummaryDTO{ID: t.Event.ID, Title: t.Event.Title}
	}
	if t.EventTicketTier.ID != 0 {
		out.EventTicketTier = &TicketTierSummaryDTO{
			ID:           t.EventTicketTier.ID,
			EventID:      t.EventTicketTier.EventID,
			CategoryName: t.EventTicketTier.CategoryName,
			Price:        t.EventTicketTier.Price,
			Status:       string(t.EventTicketTier.Status),
		}
	}
	if t.Customer.ID != 0 {
		out.Customer = &TicketCustomerSummaryDTO{
			ID:        t.Customer.ID,
			FirstName: t.Customer.FirstName,
			LastName:  t.Customer.LastName,
			Email:     t.Customer.Email,
		}
	}
	return out
}

// MapTicketsToItemDTOs maps a slice of tickets after preload.
func MapTicketsToItemDTOs(tickets []models.Ticket) []TicketItemDTO {
	out := make([]TicketItemDTO, len(tickets))
	for i := range tickets {
		out[i] = MapTicketToItemDTO(&tickets[i])
	}
	return out
}
