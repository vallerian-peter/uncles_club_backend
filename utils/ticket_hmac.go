package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TicketSignatureHMACHex returns HMAC-SHA256(ticketID as decimal ASCII, secret) as hex.
// The ticket ID must be the stable DB primary key after insert.
func TicketSignatureHMACHex(ticketID uint, secret string) string {
	if secret == "" || ticketID == 0 {
		return ""
	}
	h := hmac.New(sha256.New, []byte(secret))
	idStr := strconv.FormatUint(uint64(ticketID), 10)
	h.Write([]byte(idStr))
	return hex.EncodeToString(h.Sum(nil))
}

// TicketQRPayload returns "ticketID.signatureHex" for encoding in a QR code.
func TicketQRPayload(ticketID uint, secret string) string {
	sig := TicketSignatureHMACHex(ticketID, secret)
	if sig == "" {
		return ""
	}
	return fmt.Sprintf("%d.%s", ticketID, sig)
}

// TicketHMACSecret returns TICKET_HMAC_SECRET from the environment (trimmed).
func TicketHMACSecret() string {
	return strings.TrimSpace(os.Getenv("TICKET_HMAC_SECRET"))
}

// VerifyTicketQRPayload parses payload as "ticketID.signatureHex", recomputes HMAC, and
// returns the ticket ID if the signature is valid. Uses constant-time comparison.
func VerifyTicketQRPayload(payload string, secret string) (ticketID uint, ok bool) {
	payload = strings.TrimSpace(payload)
	if payload == "" || secret == "" {
		return 0, false
	}
	parts := strings.SplitN(payload, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return 0, false
	}
	id64, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil || id64 == 0 {
		return 0, false
	}
	ticketID = uint(id64)
	expected := TicketSignatureHMACHex(ticketID, secret)
	got := parts[1]
	if len(expected) != len(got) {
		return 0, false
	}
	if subtle.ConstantTimeCompare([]byte(expected), []byte(got)) != 1 {
		return 0, false
	}
	return ticketID, true
}
