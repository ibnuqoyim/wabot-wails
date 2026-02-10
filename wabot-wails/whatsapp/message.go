package whatsapp

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types/events"
)

// Message represents a WhatsApp message
type Message struct {
	ID          string `json:"id"`
	From        string `json:"from"`        // Original JID (may include device ID or be LID)
	PhoneNumber string `json:"phoneNumber"` // Phone number for grouping (extracted from Sender.User)
	FromName    string `json:"fromName"`
	Text        string `json:"text"`
	Type        string `json:"type"` // text, image, video, audio, document, sticker, unsupported
	Timestamp   int64  `json:"timestamp"`
	IsGroup     bool   `json:"isGroup"`
	IsFromMe    bool   `json:"isFromMe"` // true if message is from bot
}

// MessageStore holds received messages with database persistence
type MessageStore struct {
	messages []Message
	db       *sql.DB
}

// NewMessageStore creates a new message store with database
func NewMessageStore(dbPath string) (*MessageStore, error) {
	db, err := InitMessageDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize message DB: %w", err)
	}

	// Load existing messages from database
	messages, err := LoadMessages(db, 100)
	if err != nil {
		log.Printf("Failed to load messages from DB: %v", err)
		messages = []Message{}
	}

	return &MessageStore{
		messages: messages,
		db:       db,
	}, nil
}

// AddMessage adds a message to the store and database
func (ms *MessageStore) AddMessage(msg Message) {
	ms.messages = append(ms.messages, msg)

	// Save to database
	if ms.db != nil {
		if err := SaveMessage(ms.db, msg); err != nil {
			log.Printf("Failed to save message to DB: %v", err)
		}
	}

	// Keep only last 100 messages in memory
	if len(ms.messages) > 100 {
		ms.messages = ms.messages[len(ms.messages)-100:]
	}
}

// GetMessages returns all stored messages
func (ms *MessageStore) GetMessages() []Message {
	return ms.messages
}

// Clear removes all messages
func (ms *MessageStore) Clear() {
	ms.messages = make([]Message, 0)
}

// GetDB returns the database connection
func (ms *MessageStore) GetDB() *sql.DB {
	return ms.db
}

// ClearMessages clears all messages from memory
func (ms *MessageStore) ClearMessages() {
	ms.messages = make([]Message, 0)
}

// NormalizeJID extracts a consistent identifier from different JID formats
// This is used to group messages from the same user across different devices
// Examples:
// - "6282115645571:75@s.whatsapp.net" -> "6282115645571@s.whatsapp.net" (remove device ID)
// - "248433927557286@lid" -> "248433927557286@lid" (keep as is)
// - "6282115645571@s.whatsapp.net" -> "6282115645571@s.whatsapp.net"
func NormalizeJID(jid string) string {
	// Remove device ID (e.g., ":75") from WhatsApp Web/Desktop JID
	if strings.Contains(jid, ":") && strings.Contains(jid, "@s.whatsapp.net") {
		parts := strings.Split(jid, ":")
		if len(parts) >= 2 {
			// Get phone number part and add back @s.whatsapp.net
			phonePart := parts[0]
			return phonePart + "@s.whatsapp.net"
		}
	}
	// Return as is for other formats (LID, normal JID, etc.)
	return jid
}

// ExtractPhoneFromJID extracts phone number from JID for grouping conversations
// For @s.whatsapp.net: extracts the phone number part
// For @lid: returns the LID as-is (will be used as identifier)
func ExtractPhoneFromJID(jid string) string {
	// Extract from @s.whatsapp.net format
	if strings.Contains(jid, "@s.whatsapp.net") {
		parts := strings.Split(jid, "@")
		if len(parts) > 0 {
			// Remove device ID if present (e.g., "6282115645571:75" -> "6282115645571")
			phonePart := strings.Split(parts[0], ":")[0]
			return phonePart
		}
	}
	// For @lid, return as-is
	// Note: The actual phone number should come from evt.Info.Sender.User in ParseMessage
	return jid
}

func getKey(s string) string {
	if idx := strings.Index(s, ":"); idx != -1 {
		return s[:idx]
	}
	return s
}

// ParseMessage converts WhatsApp event to Message struct
func ParseMessage(evt *events.Message) Message {

	jid := evt.Info.Sender.String()
	if strings.HasSuffix(jid, "lid") {
		jid = evt.Info.MessageSource.SenderAlt.String()
	}

	// evt.Info.Sender.User contains the phone number for both @s.whatsapp.net and @lid formats
	// This is the key to grouping messages from the same user across different devices
	phoneNumber := strings.TrimSuffix(jid, "@s.whatsapp.net")
	phoneNumber = getKey(phoneNumber)

	msg := Message{
		ID:          evt.Info.ID,
		From:        NormalizeJID(jid), // Normalized JID for consistency
		PhoneNumber: phoneNumber,       // Phone number for grouping conversations
		Timestamp:   evt.Info.Timestamp.Unix(),
		IsGroup:     evt.Info.IsGroup,
		Type:        "text", // default type
	}

	// Get sender name
	if evt.Info.PushName != "" {
		msg.FromName = evt.Info.PushName
	} else {
		msg.FromName = phoneNumber // Use phone as fallback
	}

	// Extract message text and type
	if evt.Message.GetConversation() != "" {
		msg.Text = evt.Message.GetConversation()
		msg.Type = "text"
	} else if evt.Message.GetExtendedTextMessage() != nil {
		msg.Text = evt.Message.GetExtendedTextMessage().GetText()
		msg.Type = "text"
	} else if evt.Message.GetImageMessage() != nil {
		msg.Text = "[Image]"
		msg.Type = "image"
		if caption := evt.Message.GetImageMessage().GetCaption(); caption != "" {
			msg.Text = fmt.Sprintf("[Image] %s", caption)
		}
	} else if evt.Message.GetVideoMessage() != nil {
		msg.Text = "[Video]"
		msg.Type = "video"
		if caption := evt.Message.GetVideoMessage().GetCaption(); caption != "" {
			msg.Text = fmt.Sprintf("[Video] %s", caption)
		}
	} else if evt.Message.GetAudioMessage() != nil {
		msg.Text = "[Audio]"
		msg.Type = "audio"
	} else if evt.Message.GetDocumentMessage() != nil {
		msg.Text = "[Document]"
		msg.Type = "document"
		if fileName := evt.Message.GetDocumentMessage().GetFileName(); fileName != "" {
			msg.Text = fmt.Sprintf("[Document] %s", fileName)
		}
	} else if evt.Message.GetStickerMessage() != nil {
		msg.Text = "[Sticker]"
		msg.Type = "sticker"
	} else if evt.Message.GetContactMessage() != nil {
		msg.Text = "[Contact]"
		msg.Type = "contact"
		if displayName := evt.Message.GetContactMessage().GetDisplayName(); displayName != "" {
			msg.Text = fmt.Sprintf("[Contact] %s", displayName)
		}
	} else if evt.Message.GetLocationMessage() != nil {
		msg.Text = "[Location]"
		msg.Type = "location"
	} else {
		msg.Text = "[Unsupported message type]"
		msg.Type = "unsupported"
	}

	return msg
}

// FormatTimestamp converts Unix timestamp to readable format
func FormatTimestamp(timestamp int64) string {
	t := time.Unix(timestamp, 0)
	now := time.Now()

	// If today, show time only
	if t.Day() == now.Day() && t.Month() == now.Month() && t.Year() == now.Year() {
		return t.Format("15:04")
	}

	// If this year, show date and time without year
	if t.Year() == now.Year() {
		return t.Format("02 Jan 15:04")
	}

	// Otherwise show full date and time
	return t.Format("02 Jan 2006 15:04")
}

// DeleteMessage deletes a single message by ID
func DeleteMessage(db *sql.DB, id string) error {
	_, err := db.Exec("DELETE FROM messages WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}
	return nil
}

// DeleteAllMessages deletes all messages from the database
func DeleteAllMessages(db *sql.DB) error {
	_, err := db.Exec("DELETE FROM messages")
	if err != nil {
		return fmt.Errorf("failed to delete all messages: %w", err)
	}
	return nil
}

// DeleteMessagesByContact deletes all messages from a specific contact
func DeleteMessagesByContact(db *sql.DB, from string) error {
	_, err := db.Exec("DELETE FROM messages WHERE from_jid = ?", from)
	if err != nil {
		return fmt.Errorf("failed to delete messages by contact: %w", err)
	}
	return nil
}
