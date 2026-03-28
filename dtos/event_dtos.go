package dtos

import (
	"time"

	"github.com/Uncles_Club_Backend/models"
)

// ─── Create DTOs ────────────────────────────────────────────────────────────

type EventCreateDTO struct {
	Title       string     `json:"title" binding:"required,min=2,max=100"`
	Description string     `json:"description" binding:"required,min=2,max=500"`
	Location    *string    `json:"location"`
	StartTime   time.Time  `json:"start_time" binding:"required"`
	EndTime     *time.Time `json:"end_time"`
	Capacity    *int       `json:"capacity"`
	CreatedByID uint                 `json:"created_by_id" binding:"required"`
	Tiers       []EventTierCreateDTO `json:"tiers,omitempty"`
}

type EventTierCreateDTO struct {
	CategoryName string   `json:"category_name" binding:"required,min=2,max=50"`
	Price        float64  `json:"price" binding:"required,gte=0"`
	Capacity     *int     `json:"capacity"`
	Description  *string  `json:"description"`
}

// ─── Update DTOs (partial update; pointers = optional) ──────────────────────

type EventUpdateDTO struct {
	Title       *string              `json:"title"`
	Description *string              `json:"description"`
	Location    *string              `json:"location"`
	StartTime   *time.Time            `json:"start_time"`
	EndTime     *time.Time            `json:"end_time"`
	Capacity    *int                  `json:"capacity"`
	Status      *string               `json:"status"`
	Tiers       []EventTierUpdateDTO  `json:"tiers,omitempty"`
}

type EventTierUpdateDTO struct {
	ID           *uint    `json:"id"` // nil = create new; set = update existing
	CategoryName *string  `json:"category_name" binding:"omitempty,min=2,max=50"`
	Price        *float64 `json:"price" binding:"omitempty,gte=0"`
	Capacity     *int     `json:"capacity"`
	Description  *string  `json:"description"`
	Status       *string  `json:"status"`
}

// ─── Response DTOs (structured, no circular refs) ────────────────────────────
//
// SuccessResponse.Data shape for events:
//   - GET /events: []EventWithTiersDTO
//   - GET|POST|PUT single: EventWithTiersDTO — { id, title, ..., CreatedAt, UpdatedAt, DeletedAt?, tiers: [...] }
type EventResponseDTO struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    EventWithTiersDTO `json:"data"`
}

// EventWithTiersDTO flattens event fields and nests tiers (JSON: one object, not event + tiers siblings)
type EventWithTiersDTO struct {
	EventItemDTO
	Tiers []EventTierItemDTO `json:"tiers"`
}

type EventItemDTO struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Location    *string    `json:"location"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	Capacity    *int       `json:"capacity"`
	Status      string     `json:"status"`
	CreatedByID uint       `json:"created_by_id"`
	CreatedAt   time.Time  `json:"CreatedAt"`
	UpdatedAt   time.Time  `json:"UpdatedAt"`
	DeletedAt   *time.Time `json:"DeletedAt,omitempty"`
}

type EventTierItemDTO struct {
	ID           uint       `json:"id"`
	EventID      uint       `json:"event_id"`
	CategoryName string     `json:"category_name"`
	Price        float64    `json:"price"`
	Capacity     *int       `json:"capacity"`
	Description  *string    `json:"description"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"CreatedAt"`
	UpdatedAt    time.Time  `json:"UpdatedAt"`
	DeletedAt    *time.Time `json:"DeletedAt,omitempty"`
}

// MapEventToItemDTO maps models.Event to EventItemDTO (excludes nested relations)
func MapEventToItemDTO(e *models.Event) EventItemDTO {
	out := EventItemDTO{
		ID:          e.ID,
		Title:       e.Title,
		Description: e.Description,
		Location:    e.Location,
		StartTime:   e.StartTime,
		EndTime:     e.EndTime,
		Capacity:    e.Capacity,
		Status:      string(e.Status),
		CreatedByID: e.CreatedByID,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
	if e.DeletedAt.Valid {
		t := e.DeletedAt.Time
		out.DeletedAt = &t
	}
	return out
}

// MapEventToWithTiersDTO maps models.Event (with Preloaded EventTicketTiers) to EventWithTiersDTO
func MapEventToWithTiersDTO(e *models.Event) EventWithTiersDTO {
	tiers := make([]EventTierItemDTO, 0, len(e.EventTicketTiers))
	for i := range e.EventTicketTiers {
		tiers = append(tiers, MapEventTierToItemDTO(&e.EventTicketTiers[i]))
	}
	return EventWithTiersDTO{
		EventItemDTO: MapEventToItemDTO(e),
		Tiers:        tiers,
	}
}

// MapEventTierToItemDTO maps models.EventTicketTier to EventTierItemDTO (excludes Event to avoid recursion)
func MapEventTierToItemDTO(t *models.EventTicketTier) EventTierItemDTO {
	out := EventTierItemDTO{
		ID:           t.ID,
		EventID:      t.EventID,
		CategoryName: t.CategoryName,
		Price:        t.Price,
		Capacity:     t.Capacity,
		Description:  t.Description,
		Status:       string(t.Status),
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
	if t.DeletedAt.Valid {
		ts := t.DeletedAt.Time
		out.DeletedAt = &ts
	}
	return out
}
