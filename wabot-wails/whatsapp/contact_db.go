package whatsapp

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ContactPersonalization represents personalization data for a contact
type ContactPersonalization struct {
	JID       string    `json:"jid"`
	Notes     string    `json:"notes"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ContactWithPersonalization combines whatsmeow contact with personalization
type ContactWithPersonalization struct {
	JID          string    `json:"jid"`
	Name         string    `json:"name"`
	PhoneNumber  string    `json:"phoneNumber"`
	Notes        string    `json:"notes"`
	BusinessName string    `json:"businessName"`
	PushName     string    `json:"pushName"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// InitContactPersonalizationDB initializes the contact personalization table
func InitContactPersonalizationDB(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS contact_personalization (
		jid TEXT PRIMARY KEY,
		notes TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_contact_personalization_jid ON contact_personalization(jid);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create contact_personalization schema: %w", err)
	}

	return nil
}

// SaveContactPersonalization saves or updates contact personalization
func SaveContactPersonalization(db *sql.DB, jid, notes string) error {
	_, err := db.Exec(`
		INSERT INTO contact_personalization (jid, notes, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(jid) DO UPDATE SET
			notes = excluded.notes,
			updated_at = CURRENT_TIMESTAMP
	`, jid, notes)

	if err != nil {
		return fmt.Errorf("failed to save contact personalization: %w", err)
	}
	return nil
}

// GetContactPersonalization retrieves personalization for a contact
func GetContactPersonalization(db *sql.DB, jid string) (*ContactPersonalization, error) {
	personalization := &ContactPersonalization{}
	err := db.QueryRow(
		"SELECT jid, notes, updated_at FROM contact_personalization WHERE jid = ?",
		jid,
	).Scan(&personalization.JID, &personalization.Notes, &personalization.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil // No personalization found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get contact personalization: %w", err)
	}
	return personalization, nil
}

// GetAllContactsWithPersonalization retrieves all contacts from whatsmeow with personalization
func GetAllContactsWithPersonalization(db *sql.DB) ([]ContactWithPersonalization, error) {
	// Query whatsmeow contacts table with left join to personalization
	rows, err := db.Query(`
		SELECT 
			c.their_jid as jid,
			COALESCE(c.full_name, c.first_name, '') as name,
			COALESCE(c.push_name, '') as push_name,
			COALESCE(c.business_name, '') as business_name,
			COALESCE(cp.notes, '') as notes
		FROM whatsmeow_contacts c
		LEFT JOIN contact_personalization cp ON c.their_jid = cp.jid
		WHERE c.their_jid != ''
		ORDER BY c.full_name, c.first_name
	`)

	if err != nil {
		// If whatsmeow_contacts table doesn't exist, return empty list
		return []ContactWithPersonalization{}, nil
	}
	defer rows.Close()

	contacts := []ContactWithPersonalization{}
	for rows.Next() {
		var contact ContactWithPersonalization

		err := rows.Scan(
			&contact.JID,
			&contact.Name,
			&contact.PushName,
			&contact.BusinessName,
			&contact.Notes,
		)
		if err != nil {
			continue
		}

		// Extract phone number from JID
		if len(contact.JID) > 0 {
			// JID format: 6282115645571@s.whatsapp.net
			phoneNumber := ""
			for _, r := range contact.JID {
				if r == '@' {
					break
				}
				phoneNumber += string(r)
			}
			contact.PhoneNumber = phoneNumber
		}

		contacts = append(contacts, contact)
	}

	return contacts, nil
}

// DeleteContactPersonalization deletes contact personalization
func DeleteContactPersonalization(db *sql.DB, jid string) error {
	_, err := db.Exec("DELETE FROM contact_personalization WHERE jid = ?", jid)
	if err != nil {
		return fmt.Errorf("failed to delete contact personalization: %w", err)
	}
	return nil
}
