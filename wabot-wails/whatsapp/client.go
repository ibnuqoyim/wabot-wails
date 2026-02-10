package whatsapp

import (
	"context"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	_ "github.com/mattn/go-sqlite3"
)

type WAClient struct {
	client       *whatsmeow.Client
	container    *sqlstore.Container
	eventHandler func(*events.Message)
	qrChan       <-chan whatsmeow.QRChannelItem
	isConnected  bool
	mu           sync.RWMutex
}

// NewWAClient creates a new WhatsApp client with SQLite store
func NewWAClient(dbPath string) (*WAClient, error) {
	// Setup database container
	container, err := sqlstore.New(context.Background(), "sqlite3", fmt.Sprintf("file:%s?_foreign_keys=on", dbPath), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create store: %w", err)
	}

	// Get first device from store or create new one
	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	// Create WhatsApp client
	client := whatsmeow.NewClient(deviceStore, nil)

	return &WAClient{
		client:    client,
		container: container,
	}, nil
}

// SetEventHandler sets the message event handler
func (w *WAClient) SetEventHandler(handler func(*events.Message)) {
	w.eventHandler = handler
	w.client.AddEventHandler(w.handleEvent)
}

// handleEvent processes WhatsApp events
func (w *WAClient) handleEvent(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		if w.eventHandler != nil {
			w.eventHandler(v)
		}
	case *events.Connected:
		w.mu.Lock()
		w.isConnected = true
		w.mu.Unlock()
	case *events.Disconnected:
		w.mu.Lock()
		w.isConnected = false
		w.mu.Unlock()
	}
}

// Connect establishes connection to WhatsApp
func (w *WAClient) Connect() error {
	if w.client.Store.ID == nil {
		// New device, need QR code
		w.qrChan, _ = w.client.GetQRChannel(context.Background())
	}

	err := w.client.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	return nil
}

// GetQRCode waits for and returns QR code as base64 PNG image
func (w *WAClient) GetQRCode() (string, error) {
	if w.qrChan == nil {
		return "", fmt.Errorf("QR channel not initialized")
	}

	// Wait for QR code with timeout
	timeout := time.After(30 * time.Second)

	for {
		select {
		case evt := <-w.qrChan:
			if evt.Event == "code" {
				// Generate QR code image
				qrPNG, err := qrcode.Encode(evt.Code, qrcode.Medium, 256)
				if err != nil {
					return "", fmt.Errorf("failed to generate QR code: %w", err)
				}

				// Convert to base64
				qrBase64 := base64.StdEncoding.EncodeToString(qrPNG)
				return "data:image/png;base64," + qrBase64, nil
			} else if evt.Event == "success" {
				// Login successful
				w.mu.Lock()
				w.isConnected = true
				w.mu.Unlock()
				return "", nil
			}
		case <-timeout:
			return "", fmt.Errorf("QR code timeout")
		}
	}
}

// IsConnected returns the connection status
func (w *WAClient) IsConnected() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.isConnected
}

// HasSession checks if there's an existing session
func (w *WAClient) HasSession() bool {
	return w.client.Store.ID != nil
}

// Disconnect closes the WhatsApp connection
func (w *WAClient) Disconnect() {
	if w.client != nil {
		w.client.Disconnect()
	}
}

// Logout removes the device from WhatsApp and deletes session
func (w *WAClient) Logout() error {
	if w.client != nil {
		err := w.client.Logout(context.Background())
		if err != nil {
			return fmt.Errorf("failed to logout: %w", err)
		}
		w.client.Disconnect()
	}

	w.mu.Lock()
	w.isConnected = false
	w.mu.Unlock()

	return nil
}

// SendMessage sends a text message to a contact
func (w *WAClient) SendMessage(jid types.JID, message string) error {
	if !w.IsConnected() {
		return fmt.Errorf("not connected to WhatsApp")
	}

	// Create message
	msg := &waProto.Message{
		Conversation: &message,
	}

	// Send message
	_, err := w.client.SendMessage(context.Background(), jid, msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// SendStatus posts a text status/story
func (w *WAClient) SendStatus(message string) error {
	if !w.IsConnected() {
		return fmt.Errorf("not connected to WhatsApp")
	}

	// Create status message
	msg := &waProto.Message{
		Conversation: &message,
	}

	// Status JID is a special broadcast list
	statusJID := types.NewJID("status", types.BroadcastServer)

	// Send status
	_, err := w.client.SendMessage(context.Background(), statusJID, msg)
	if err != nil {
		return fmt.Errorf("failed to send status: %w", err)
	}

	return nil
}

// GetContacts returns list of contacts from WhatsApp
func (w *WAClient) GetContacts() ([]Contact, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("not connected to WhatsApp")
	}

	contacts := []Contact{}

	// Get contacts from store
	storeContacts, err := w.client.Store.Contacts.GetAllContacts(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts: %w", err)
	}

	// Convert to Contact struct
	for jid, contact := range storeContacts {
		contacts = append(contacts, Contact{
			JID:   jid.String(),
			Name:  contact.FullName,
			Phone: FormatPhone(jid.String()),
		})
	}

	return contacts, nil
}
