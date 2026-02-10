package whatsapp

import (
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow/types"
)

// Contact represents a WhatsApp contact
type Contact struct {
	JID   string `json:"jid"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// ParseJID converts phone number to WhatsApp JID
// Phone number should be in format: 628123456789 (country code + number without +)
// Also handles existing JID format: 6282115645571@s.whatsapp.net
func ParseJID(phone string) (types.JID, error) {
	// If already in JID format, parse it directly
	if strings.Contains(phone, "@") {
		// Remove device ID if present (e.g., "6282115645571:75@s.whatsapp.net" -> "6282115645571@s.whatsapp.net")
		parts := strings.Split(phone, "@")
		if len(parts) == 2 {
			// Remove device ID from user part
			userPart := strings.Split(parts[0], ":")[0]
			phone = userPart + "@" + parts[1]
		}

		jid, err := types.ParseJID(phone)
		if err != nil {
			return types.JID{}, fmt.Errorf("invalid JID format: %w", err)
		}
		return jid, nil
	}

	// Remove any non-digit characters
	phone = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	// Remove leading + if exists
	phone = strings.TrimPrefix(phone, "+")

	// Validate phone number
	if len(phone) < 10 {
		return types.JID{}, fmt.Errorf("invalid phone number: too short")
	}

	// Create JID
	jid := types.NewJID(phone, types.DefaultUserServer)
	return jid, nil
}

// FormatPhone formats JID to readable phone number
func FormatPhone(jid string) string {
	// Extract phone number from JID (format: 628123456789@s.whatsapp.net)
	parts := strings.Split(jid, "@")
	if len(parts) > 0 {
		return parts[0]
	}
	return jid
}
