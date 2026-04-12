package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Uncles_Club_Backend/dtos"
	"github.com/Uncles_Club_Backend/initializers"
	"github.com/Uncles_Club_Backend/models"
	"github.com/Uncles_Club_Backend/utils"
	"gorm.io/gorm"
)

// allFiniteCapacityTiersSoldOut is true when the event has at least one tier with capacity > 0
// and every such tier has sold count >= capacity.
func allFiniteCapacityTiersSoldOut(db *gorm.DB, eventID uint) (bool, error) {
	var tiers []models.EventTicketTier
	if err := db.Where("event_id = ?", eventID).Find(&tiers).Error; err != nil {
		return false, err
	}
	hasFinite := false
	for i := range tiers {
		cap := tiers[i].Capacity
		if cap == nil || *cap <= 0 {
			continue
		}
		hasFinite = true
		var sold int64
		if err := db.Model(&models.Ticket{}).Where("event_ticket_tier_id = ?", tiers[i].ID).Count(&sold).Error; err != nil {
			return false, err
		}
		if sold < int64(*cap) {
			return false, nil
		}
	}
	if !hasFinite {
		return false, nil
	}
	return true, nil
}

// randomHex returns n random bytes encoded as hex (2*n hex chars).
func randomHex(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetTickets lists all tickets with event, tier, and customer preloaded for admin views.
func GetTickets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		utils.RespondLocalizedError(w, r, http.StatusMethodNotAllowed, utils.ErrKeyAPIInvalidMethod)
		return
	}

	var tickets []models.Ticket
	db := initializers.DB
	result := db.
		Preload("Event").
		Preload("EventTicketTier").
		Preload("Customer").
		Order("id DESC").
		Find(&tickets)

	if result.Error != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyAPIDatabase, result.Error)
		return
	}

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapTicketsToItemDTOs(tickets),
		Message: "Tickets fetched successfully",
	})
}

// CreateTicket issues one ticket for an event tier and customer. Server sets ticket_code,
// HMAC-SHA256 signature over the ticket ID (see utils.TicketSignatureHMACHex), and qr_code_data as "id.signature".
func CreateTicket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		utils.RespondLocalizedError(w, r, http.StatusMethodNotAllowed, utils.ErrKeyAPIInvalidMethod)
		return
	}

	hmacSecret := utils.TicketHMACSecret()
	if hmacSecret == "" {
		utils.RespondLocalizedError(w, r, http.StatusInternalServerError, utils.ErrKeyTicketHMACSecretMissing)
		return
	}

	var dto dtos.TicketCreateDTO
	err := json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketParseBody)
		return
	}

	if dto.EventID == 0 {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketEventIDRequired)
		return
	}
	if dto.EventTicketTierID == 0 {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketTierIDRequired)
		return
	}
	if dto.CustomerID == 0 {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketCustomerIDRequired)
		return
	}

	db := initializers.DB

	var event models.Event
	if err := db.Where("id = ?", dto.EventID).First(&event).Error; err != nil {
		utils.RespondLocalizedError(w, r, http.StatusNotFound, utils.ErrKeyTicketEventNotFound)
		return
	}

	var tier models.EventTicketTier
	if err := db.Where("id = ? AND event_id = ?", dto.EventTicketTierID, dto.EventID).First(&tier).Error; err != nil {
		utils.RespondLocalizedError(w, r, http.StatusNotFound, utils.ErrKeyTicketTierNotFound)
		return
	}

	var customer models.Customer
	if err := db.Where("id = ?", dto.CustomerID).First(&customer).Error; err != nil {
		utils.RespondLocalizedError(w, r, http.StatusNotFound, utils.ErrKeyTicketCustomerNotFound)
		return
	}

	var existingForEvent int64
	if err := db.Model(&models.Ticket{}).Where("event_id = ? AND customer_id = ?", dto.EventID, dto.CustomerID).Count(&existingForEvent).Error; err != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketVerifyEligibility, err)
		return
	}
	if existingForEvent > 0 {
		utils.RespondLocalizedError(w, r, http.StatusConflict, utils.ErrKeyTicketDuplicatePerEvent)
		return
	}

	if tier.Capacity != nil && *tier.Capacity > 0 {
		var sold int64
		if err := db.Model(&models.Ticket{}).Where("event_ticket_tier_id = ?", tier.ID).Count(&sold).Error; err != nil {
			utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketVerifyEligibility, err)
			return
		}
		if sold >= int64(*tier.Capacity) {
			utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketTierSoldOut)
			return
		}
	}

	var ticketCode string
	uniqueCode := false
	for attempt := 0; attempt < 8; attempt++ {
		code, err := randomHex(6)
		if err != nil {
			utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketGenerateCode, err)
			return
		}
		ticketCode = "UC-" + code

		var existing models.Ticket
		err = db.Where("ticket_code = ?", ticketCode).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			uniqueCode = true
			break
		}
		if err != nil {
			utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketUniquenessCheck, err)
			return
		}
	}
	if !uniqueCode {
		utils.RespondLocalizedError(w, r, http.StatusInternalServerError, utils.ErrKeyTicketCodeAllocation)
		return
	}

	placeholderSig, err := randomHex(24)
	if err != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketGenerateSignature, err)
		return
	}
	// Unique placeholder until we have ticket.ID; real signature is HMAC-SHA256(id|secret) hex (64 chars).
	placeholderSig = "P:" + placeholderSig

	ticket := models.Ticket{
		TicketCode:        ticketCode,
		Signature:         placeholderSig,
		QRCodeData:        placeholderSig,
		EventID:           dto.EventID,
		EventTicketTierID: dto.EventTicketTierID,
		CustomerID:        dto.CustomerID,
		UsedAt:            nil,
		Status:            models.TicketStatusActive,
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&ticket).Error; err != nil {
			return err
		}
		realSig := utils.TicketSignatureHMACHex(ticket.ID, hmacSecret)
		if realSig == "" {
			return fmt.Errorf("empty ticket signature for id %d", ticket.ID)
		}
		qrData := fmt.Sprintf("%d.%s", ticket.ID, realSig)
		if err := tx.Model(&models.Ticket{}).Where("id = ?", ticket.ID).Updates(map[string]interface{}{
			"signature":    realSig,
			"qr_code_data": qrData,
		}).Error; err != nil {
			return err
		}
		var soldAfter int64
		if err := tx.Model(&models.Ticket{}).Where("event_ticket_tier_id = ?", tier.ID).Count(&soldAfter).Error; err != nil {
			return err
		}
		if tier.Capacity != nil && *tier.Capacity > 0 && soldAfter >= int64(*tier.Capacity) {
			if err := tx.Model(&models.EventTicketTier{}).Where("id = ?", tier.ID).Update("status", models.EventTierStatusFull).Error; err != nil {
				return err
			}
		}
		var ev models.Event
		if err := tx.Where("id = ?", dto.EventID).First(&ev).Error; err != nil {
			return err
		}
		if ev.Status != models.Completed && ev.Status != models.Canceled {
			allSold, err := allFiniteCapacityTiersSoldOut(tx, dto.EventID)
			if err != nil {
				return err
			}
			if allSold {
				if err := tx.Model(&models.Event{}).Where("id = ?", dto.EventID).Update("status", models.Full).Error; err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyTicketCreateFailed, err)
		return
	}

	db.Preload("Event").Preload("EventTicketTier").Preload("Customer").First(&ticket, ticket.ID)

	json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapTicketToItemDTO(&ticket),
		Message: "Ticket created successfully",
	})
}

// normalizeTicketCode returns canonical "UC-" + 12 lowercase hex or empty if invalid.
func normalizeTicketCode(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	const pref = "uc-"
	var suffix string
	if strings.HasPrefix(lower, pref) {
		if len(s) < len(pref) {
			return ""
		}
		suffix = s[len(pref):]
	} else {
		suffix = lower
	}
	suffix = strings.ToLower(suffix)
	if len(suffix) != 12 {
		return ""
	}
	for _, c := range suffix {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return ""
		}
	}
	return "UC-" + suffix
}

func redeemAndRespondGate(w http.ResponseWriter, r *http.Request, db *gorm.DB, ticket *models.Ticket, successMsg string) {
	w.Header().Set("Content-Type", "application/json")
	if ticket.Status != models.TicketStatusActive {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketGateDenied)
		return
	}
	if ticket.UsedAt != nil {
		utils.RespondLocalizedError(w, r, http.StatusConflict, utils.ErrKeyTicketAlreadyUsed)
		return
	}
	now := time.Now()
	res := db.Model(&models.Ticket{}).Where("id = ? AND used_at IS NULL AND status = ?", ticket.ID, models.TicketStatusActive).
		Updates(map[string]interface{}{"used_at": now})
	if res.Error != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyAPIDatabase, res.Error)
		return
	}
	if res.RowsAffected == 0 {
		utils.RespondLocalizedError(w, r, http.StatusConflict, utils.ErrKeyTicketAlreadyUsed)
		return
	}
	if err := db.Preload("Event").Preload("EventTicketTier").Preload("Customer").First(ticket, ticket.ID).Error; err != nil {
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyAPIDatabase, err)
		return
	}
	_ = json.NewEncoder(w).Encode(dtos.SuccessResponse{
		Success: true,
		Data:    dtos.MapTicketToItemDTO(ticket),
		Message: successMsg,
	})
}

// VerifyTicketQR accepts qr_code_data from a scan, verifies HMAC(id, secret), loads the ticket,
// and ensures the payload matches the row (detects counterfeits without the server secret).
func VerifyTicketQR(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		utils.RespondLocalizedError(w, r, http.StatusMethodNotAllowed, utils.ErrKeyAPIInvalidMethod)
		return
	}

	if !utils.RequireGateBearer(w, r) {
		return
	}

	secret := utils.TicketHMACSecret()
	if secret == "" {
		utils.RespondLocalizedError(w, r, http.StatusInternalServerError, utils.ErrKeyTicketHMACSecretMissing)
		return
	}

	var body dtos.TicketVerifyQRRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketParseBody)
		return
	}

	payload := strings.TrimSpace(body.QRCodeData)
	if payload == "" {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketInvalidQR)
		return
	}

	id, ok := utils.VerifyTicketQRPayload(payload, secret)
	if !ok {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketInvalidQR)
		return
	}

	db := initializers.DB
	var ticket models.Ticket
	if err := db.Preload("Event").Preload("EventTicketTier").Preload("Customer").First(&ticket, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.RespondLocalizedError(w, r, http.StatusNotFound, utils.ErrKeyTicketNotFound)
			return
		}
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyAPIDatabase, err)
		return
	}

	if ticket.QRCodeData != payload {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketInvalidQR)
		return
	}

	redeemAndRespondGate(w, r, db, &ticket, "Ticket QR verified and redeemed successfully")
}

// VerifyTicketByCode looks up a ticket by human-readable ticket_code (Bearer: admin, staff, gatekeeper).
func VerifyTicketByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		utils.RespondLocalizedError(w, r, http.StatusMethodNotAllowed, utils.ErrKeyAPIInvalidMethod)
		return
	}

	if !utils.RequireGateBearer(w, r) {
		return
	}

	var body dtos.TicketVerifyCodeRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketParseBody)
		return
	}

	code := normalizeTicketCode(body.TicketCode)
	if code == "" {
		utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketGateDenied)
		return
	}

	db := initializers.DB
	var ticket models.Ticket
	if err := db.Preload("Event").Preload("EventTicketTier").Preload("Customer").Where("ticket_code = ?", code).First(&ticket).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.RespondLocalizedError(w, r, http.StatusBadRequest, utils.ErrKeyTicketGateDenied)
			return
		}
		utils.RespondLocalizedErrorLog(w, r, http.StatusInternalServerError, utils.ErrKeyAPIDatabase, err)
		return
	}

	redeemAndRespondGate(w, r, db, &ticket, "Ticket verified and redeemed successfully")
}
