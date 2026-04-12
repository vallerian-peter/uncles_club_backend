package utils

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Uncles_Club_Backend/dtos"
)

// Stable message keys for localized API errors (use these from controllers).
const (
	ErrKeyAPIInvalidMethod = "api.invalid_method"
	ErrKeyAPIDatabase      = "api.database_error"

	ErrKeyAuthInvalidToken = "auth.invalid_token"
	ErrKeyAuthForbidden    = "auth.forbidden"

	ErrKeyTicketParseBody          = "ticket.parse_body"
	ErrKeyTicketEventIDRequired    = "ticket.event_id_required"
	ErrKeyTicketTierIDRequired     = "ticket.tier_id_required"
	ErrKeyTicketCustomerIDRequired = "ticket.customer_id_required"
	ErrKeyTicketEventNotFound      = "ticket.event_not_found"
	ErrKeyTicketTierNotFound       = "ticket.tier_not_found"
	ErrKeyTicketCustomerNotFound   = "ticket.customer_not_found"
	ErrKeyTicketVerifyEligibility  = "ticket.verify_eligibility_failed"
	ErrKeyTicketDuplicatePerEvent  = "ticket.duplicate_per_event"
	ErrKeyTicketTierSoldOut        = "ticket.tier_sold_out"
	ErrKeyTicketGenerateCode       = "ticket.generate_code_failed"
	ErrKeyTicketGenerateSignature  = "ticket.generate_signature_failed"
	ErrKeyTicketUniquenessCheck    = "ticket.uniqueness_check_failed"
	ErrKeyTicketCodeAllocation     = "ticket.code_allocation_failed"
	ErrKeyTicketCreateFailed       = "ticket.create_failed"
	ErrKeyTicketHMACSecretMissing  = "ticket.hmac_secret_missing"
	ErrKeyTicketInvalidQR          = "ticket.invalid_qr"
	ErrKeyTicketNotFound           = "ticket.not_found"
	ErrKeyTicketAlreadyUsed        = "ticket.already_used"
	ErrKeyTicketGateDenied         = "ticket.gate_denied"
)

// errorCatalog maps locale -> message key -> translated string.
var errorCatalog = map[string]map[string]string{
	"en": {
		ErrKeyAPIInvalidMethod:         "Invalid request method.",
		ErrKeyAPIDatabase:              "A database error occurred. Please try again.",
		ErrKeyAuthInvalidToken:         "Invalid or missing access token.",
		ErrKeyAuthForbidden:            "You are not allowed to perform this action.",
		ErrKeyTicketParseBody:          "Could not read the request body.",
		ErrKeyTicketEventIDRequired:    "event_id is required.",
		ErrKeyTicketTierIDRequired:     "event_ticket_tier_id is required.",
		ErrKeyTicketCustomerIDRequired: "customer_id is required.",
		ErrKeyTicketEventNotFound:      "Event not found.",
		ErrKeyTicketTierNotFound:       "Ticket tier not found for this event.",
		ErrKeyTicketCustomerNotFound:   "Customer not found.",
		ErrKeyTicketVerifyEligibility:  "Could not verify ticket eligibility. Please try again.",
		ErrKeyTicketDuplicatePerEvent:  "This customer already has a ticket for this event.",
		ErrKeyTicketTierSoldOut:        "This ticket class is full; no seats left for this tier.",
		ErrKeyTicketGenerateCode:       "Failed to generate ticket code.",
		ErrKeyTicketGenerateSignature:  "Failed to generate ticket signature.",
		ErrKeyTicketUniquenessCheck:    "Failed to validate ticket uniqueness. Please try again.",
		ErrKeyTicketCodeAllocation:     "Could not allocate a unique ticket code. Please try again.",
		ErrKeyTicketCreateFailed:       "Failed to create the ticket. Please try again.",
		ErrKeyTicketHMACSecretMissing:  "Ticket signing is not configured. Set TICKET_HMAC_SECRET.",
		ErrKeyTicketInvalidQR:          "Invalid or tampered ticket QR code.",
		ErrKeyTicketNotFound:           "Ticket not found.",
		ErrKeyTicketAlreadyUsed:        "This ticket has already been used.",
		ErrKeyTicketGateDenied:         "Ticket could not be verified. Check the code or contact support.",
	},
	"sw": {
		ErrKeyAPIInvalidMethod:         "Njia ya ombi si sahihi.",
		ErrKeyAPIDatabase:              "Hitilafu ya hifadhidata. Jaribu tena.",
		ErrKeyTicketParseBody:          "Hatukuweza kusoma mwili wa ombi.",
		ErrKeyTicketEventIDRequired:    "event_id inahitajika.",
		ErrKeyTicketTierIDRequired:     "event_ticket_tier_id inahitajika.",
		ErrKeyTicketCustomerIDRequired: "customer_id inahitajika.",
		ErrKeyTicketEventNotFound:      "Tukio halijapatikana.",
		ErrKeyTicketTierNotFound:       "Ngazi ya tiketi haijapatikana kwa tukio hili.",
		ErrKeyTicketCustomerNotFound:   "Mteja hajapatikana.",
		ErrKeyTicketVerifyEligibility:  "Hatukuweza kuthibitisha ustahiki wa tiketi. Jaribu tena.",
		ErrKeyTicketDuplicatePerEvent:  "Mteja huyu tayari ana tiketi kwa tukio hili.",
		ErrKeyTicketTierSoldOut:        "Daraja hili la tiketi limejaa; hakuna viti vilivyobaki kwa ngazi hii.",
		ErrKeyTicketGenerateCode:       "Imeshindwa kutengeneza nambari ya tiketi.",
		ErrKeyTicketGenerateSignature:  "Imeshindwa kutengeneza saini ya tiketi.",
		ErrKeyTicketUniquenessCheck:    "Imeshindwa kuthibitisha utambulisho wa tiketi. Jaribu tena.",
		ErrKeyTicketCodeAllocation:     "Hatukuweza kutoa nambari ya kipekee ya tiketi. Jaribu tena.",
		ErrKeyTicketCreateFailed:       "Imeshindwa kuunda tiketi. Jaribu tena.",
		ErrKeyTicketHMACSecretMissing:  "Utia saini wa tiketi haujasanidiwa. Weka TICKET_HMAC_SECRET.",
		ErrKeyTicketInvalidQR:          "Msimbo wa QR wa tiketi si sahihi au umebadilishwa.",
		ErrKeyTicketNotFound:           "Tiketi haijapatikana.",
		ErrKeyAuthInvalidToken:         "Token si sahihi au haupo.",
		ErrKeyAuthForbidden:            "Huna ruhusa ya kitendo hiki.",
		ErrKeyTicketAlreadyUsed:        "Tiketi hii tayari imetumika.",
		ErrKeyTicketGateDenied:         "Hatukuweza kuthibitisha tiketi. Angalia nambari au wasiliana na msaada.",
	},
}

// TranslateError returns the message for key in locale, falling back to English then key.
func TranslateError(key, locale string) string {
	if m, ok := errorCatalog[locale]; ok {
		if msg, ok := m[key]; ok && msg != "" {
			return msg
		}
	}
	if m, ok := errorCatalog[DefaultLocale]; ok {
		if msg, ok := m[key]; ok && msg != "" {
			return msg
		}
	}
	return key
}

// RespondLocalizedError writes a JSON error with translated "error", optional "code", and HTTP status.
func RespondLocalizedError(w http.ResponseWriter, r *http.Request, statusCode int, messageKey string) {
	if w == nil {
		return
	}
	loc := DefaultLocale
	if r != nil {
		loc = LocaleFromRequest(r)
	}
	msg := TranslateError(messageKey, loc)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(dtos.ErrorResponse{
		Success: false,
		Code:    messageKey,
		Error:   msg,
	})
}

// RespondLocalizedErrorLog logs the underlying cause (for operators) and sends a safe translated message to the client.
func RespondLocalizedErrorLog(w http.ResponseWriter, r *http.Request, statusCode int, messageKey string, cause error) {
	if cause != nil {
		loc := DefaultLocale
		path := ""
		if r != nil {
			loc = LocaleFromRequest(r)
			path = r.URL.Path
		}
		log.Printf("[api-error] key=%s locale=%s path=%s detail=%v", messageKey, loc, path, cause)
	}
	RespondLocalizedError(w, r, statusCode, messageKey)
}
