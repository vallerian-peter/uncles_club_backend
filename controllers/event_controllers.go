package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Uncles_Club_Backend/dtos"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// GetEvents returns every event, each with its ticket tiers nested inside the JSON (see EventWithTiersDTO).
func GetEvents(w http.ResponseWriter, r *http.Request) {
	// Step 1: Tell the browser we are sending JSON
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Only GET is allowed for listing
	if r.Method != http.MethodGet {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: Load all events from the database
	var events []models.Event
	db := initializers.DB
	result := db.Preload("EventTicketTiers").Find(&events)
	err := result.Error

	// Step 4: If the query failed, return an error JSON (same pattern as GetUsers / GetCustomers)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch events",
		})
		return
	}

	// Step 5: Convert each model into a DTO so the response has a clear shape (event fields + "tiers" array)
	data := make([]dtos.EventWithTiersDTO, 0, len(events))
	for i := range events {
		data = append(data, dtos.MapEventToWithTiersDTO(&events[i]))
	}

	// Step 6: Success response — Data is a list; each item includes its tiers
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    data,
		Message: "Events fetched successfully",
	})
}

// GetEvent returns one event by ID, with tiers included.
func GetEvent(w http.ResponseWriter, r *http.Request) {
	// Step 1: JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Method must be GET
	if r.Method != http.MethodGet {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: Read the {id} from the URL (same idea as GetUser / GetCustomer)
	vars := mux.Vars(r)
	eventID := vars["id"]
	if eventID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event ID is required",
		})
		return
	}

	// Step 4: Query one event and preload its related tiers (GORM loads EventTicketTiers in one go)
	db := initializers.DB
	var event models.Event
	result := db.Preload("EventTicketTiers").Where("id = ?", eventID).First(&event)

	// Step 5: If no row was found, say so clearly
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event not found",
		})
		return
	}

	// Step 6: Return the event as a DTO (flat event fields + "tiers" in JSON)
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapEventToWithTiersDTO(&event),
		Message: "Event retrieved successfully",
	})
}

// CreateEvent creates an event. You can send zero or more tiers in the same request body (optional).
func CreateEvent(w http.ResponseWriter, r *http.Request) {
	// Step 1: JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Only POST creates new records (same as CreateUser / CreateCustomer)
	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: Variable to hold parsed JSON — type is defined in dtos/event_dtos.go
	var dto dtos.EventCreateDTO

	// Step 4: Read JSON from the request body into dto
	err := json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to parse request body",
		})
		return
	}

	// Step 5: Basic validation — required fields for an event
	if dto.Title == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Title is required",
		})
		return
	}
	if dto.Description == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Description is required",
		})
		return
	}

	// Step 6: Build the Event model we will save (tiers are created separately in the same transaction)
	event := models.Event{
		Title:       dto.Title,
		Description: dto.Description,
		Location:    dto.Location,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
		Capacity:    dto.Capacity,
		Status:      models.Upcoming,
		CreatedByID: dto.CreatedByID,
	}

	db := initializers.DB

	// Step 7: Use a transaction so either everything saves or nothing does (like CreateCustomer with User+Customer)
	err = db.Transaction(func(tx *gorm.DB) error {
		// Step 7a: Insert the event first — GORM fills event.ID after Create
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		// Step 7b: If the client sent tiers, create each one linked to this event ID
		// Skips invalid rows (empty name or negative price) instead of failing the whole request
		for _, t := range dto.Tiers {
			if t.CategoryName == "" || t.Price < 0 {
				continue
			}
			tier := models.EventTicketTier{
				EventID:      event.ID,
				CategoryName: t.CategoryName,
				Price:        t.Price,
				Capacity:     t.Capacity,
				Description:  t.Description,
				Status:       models.EventTierStatusNotFull,
			}
			if err := tx.Create(&tier).Error; err != nil {
				return err
			}
		}
		return nil
	})

	// Step 8: If the transaction failed, return the error message
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to create event: " + err.Error(),
		})
		return
	}

	// Step 9: Reload the event with tiers so the response matches what is in the database
	db.Preload("EventTicketTiers").First(&event, event.ID)

	// Step 10: Success — same SuccessResponse shape as users/customers
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapEventToWithTiersDTO(&event),
		Message: "Event created successfully",
	})
}

// UpdateEvent updates fields you send. Tiers: if an item has an "id", we update that tier; if no id, we create a new tier.
func UpdateEvent(w http.ResponseWriter, r *http.Request) {
	// Step 1: JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Only PUT for updates (same as UpdateUser / UpdateCustomer)
	if r.Method != http.MethodPut {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: Event id from URL
	vars := mux.Vars(r)
	eventID := vars["id"]
	if eventID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event ID is required",
		})
		return
	}

	// Step 4: Parse body into EventUpdateDTO (pointers mean "only change this field if sent")
	var dto dtos.EventUpdateDTO
	err := json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to parse request body",
		})
		return
	}

	// Step 5: Load the existing event (and tiers) or 404
	db := initializers.DB
	var event models.Event
	result := db.Preload("EventTicketTiers").Where("id = ?", eventID).First(&event)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event not found",
		})
		return
	}

	// Step 6: Transaction: save event changes, then handle each tier line in dto.Tiers
	err = db.Transaction(func(tx *gorm.DB) error {
		if dto.Title != nil {
			event.Title = *dto.Title
		}
		if dto.Description != nil {
			event.Description = *dto.Description
		}
		if dto.Location != nil {
			event.Location = dto.Location
		}
		if dto.StartTime != nil {
			event.StartTime = *dto.StartTime
		}
		if dto.EndTime != nil {
			event.EndTime = dto.EndTime
		}
		if dto.Capacity != nil {
			event.Capacity = dto.Capacity
		}
		if dto.Status != nil {
			event.Status = models.EventStatus(*dto.Status)
		}

		if err := tx.Save(&event).Error; err != nil {
			return err
		}

		// Step 6b: For each tier payload entry — update by id or create new
		for _, t := range dto.Tiers {
			if t.ID != nil {
				var tier models.EventTicketTier
				if err := tx.Where("id = ? AND event_id = ?", *t.ID, event.ID).First(&tier).Error; err != nil {
					continue
				}
				if t.CategoryName != nil {
					tier.CategoryName = *t.CategoryName
				}
				if t.Price != nil {
					tier.Price = *t.Price
				}
				if t.Capacity != nil {
					tier.Capacity = t.Capacity
				}
				if t.Description != nil {
					tier.Description = t.Description
				}
				if t.Status != nil {
					tier.Status = models.EventTierStatus(*t.Status)
				}
				if err := tx.Save(&tier).Error; err != nil {
					return err
				}
			} else {
				cat := "Tier"
				price := 0.0
				if t.CategoryName != nil {
					cat = *t.CategoryName
				}
				if t.Price != nil {
					price = *t.Price
				}
				tier := models.EventTicketTier{
					EventID:      event.ID,
					CategoryName: cat,
					Price:        price,
					Capacity:     t.Capacity,
					Description:  t.Description,
					Status:       models.EventTierStatusNotFull,
				}
				if t.Status != nil {
					tier.Status = models.EventTierStatus(*t.Status)
				}
				if err := tx.Create(&tier).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to update event: " + err.Error(),
		})
		return
	}

	// Step 7: Reload and return fresh data with tiers
	db.Preload("EventTicketTiers").First(&event, event.ID)
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapEventToWithTiersDTO(&event),
		Message: "Event updated successfully",
	})
}

// DeleteEvent removes the event and everything that depends on it in a safe order:
// 1) tickets for this event, 2) ticket tiers for this event, 3) the event row.
func DeleteEvent(w http.ResponseWriter, r *http.Request) {
	// Step 1: JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Only DELETE (same pattern as DeleteUser / DeleteCustomer)
	if r.Method != http.MethodDelete {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: ID from URL
	vars := mux.Vars(r)
	eventIDStr := vars["id"]
	if eventIDStr == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event ID is required",
		})
		return
	}

	// Step 4: Convert string id to uint for numeric queries
	idParsed, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid event ID",
		})
		return
	}
	eventIDUint := uint(idParsed)

	// Step 5: Make sure the event exists
	db := initializers.DB
	var event models.Event
	if result := db.Where("id = ?", eventIDStr).First(&event); result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Event not found",
		})
		return
	}

	// Step 6: Delete in order — tickets first (they reference event and tier), then tiers, then event
	err = db.Transaction(func(tx *gorm.DB) error {
		if res := tx.Where("event_id = ?", eventIDUint).Delete(&models.Ticket{}); res.Error != nil {
			return res.Error
		}
		if res := tx.Where("event_id = ?", eventIDUint).Delete(&models.EventTicketTier{}); res.Error != nil {
			return res.Error
		}
		return tx.Delete(&event).Error
	})

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to delete event: " + err.Error(),
		})
		return
	}

	// Step 7: Success — no Data needed, same style as delete user/customer responses
	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Message: "Event and associated tiers deleted successfully",
	})
}

// DeleteEventTier deletes one tier by its own ID, and any tickets that used that tier first.
func DeleteEventTier(w http.ResponseWriter, r *http.Request) {
	// Step 1: JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Step 2: Only DELETE
	if r.Method != http.MethodDelete {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Invalid request method",
		})
		return
	}

	// Step 3: Tier id from URL (route is /events/tiers/{id})
	vars := mux.Vars(r)
	tierID := vars["id"]
	if tierID == "" {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Tier ID is required",
		})
		return
	}

	// Step 4: Find the tier
	db := initializers.DB
	var tier models.EventTicketTier
	result := db.Where("id = ?", tierID).First(&tier)
	if result.Error != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Tier not found",
		})
		return
	}

	// Step 5: Delete tickets for this tier, then the tier (so foreign keys are not violated)
	err := db.Transaction(func(tx *gorm.DB) error {
		if res := tx.Where("event_ticket_tier_id = ?", tier.ID).Delete(&models.Ticket{}); res.Error != nil {
			return res.Error
		}
		return tx.Delete(&tier).Error
	})

	if err != nil {
		json.NewEncoder(w).Encode(dtos.ErrorResponse{
			Success: false,
			Error:   "Failed to delete tier: " + err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Message: "Tier deleted successfully",
	})
}
