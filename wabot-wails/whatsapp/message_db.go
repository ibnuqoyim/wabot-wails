package whatsapp

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// InitMessageDB initializes the message database
func InitMessageDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create messages table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		from_jid TEXT NOT NULL,
		from_name TEXT,
		text TEXT,
		type TEXT,
		timestamp INTEGER,
		is_group BOOLEAN,
		is_from_me BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_messages_timestamp ON messages(timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_messages_from ON messages(from_jid);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	// Migration: Add is_from_me column if it doesn't exist
	migrationSQL := `
	ALTER TABLE messages ADD COLUMN is_from_me BOOLEAN DEFAULT 0;
	`

	// Try to add column, ignore error if column already exists
	_, _ = db.Exec(migrationSQL)

	// Migration: Add phone_number column for multi-device grouping
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN phone_number TEXT")
	_, _ = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_phone ON messages(phone_number)")

	return db, nil
}

// SaveMessage saves a message to the database
func SaveMessage(db *sql.DB, msg Message) error {
	query := `
	INSERT OR REPLACE INTO messages (id, from_jid, from_name, text, type, timestamp, is_group, is_from_me, phone_number)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.Exec(query, msg.ID, msg.From, msg.FromName, msg.Text, msg.Type, msg.Timestamp, msg.IsGroup, msg.IsFromMe, msg.PhoneNumber)
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	return nil
}

// LoadMessages loads messages from the database
func LoadMessages(db *sql.DB, limit int) ([]Message, error) {
	query := `
	SELECT id, from_jid, from_name, text, type, timestamp, is_group, COALESCE(is_from_me, 0), COALESCE(phone_number, from_jid)
	FROM messages
	ORDER BY timestamp DESC
	LIMIT ?
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	messages := []Message{}
	for rows.Next() {
		var msg Message
		err := rows.Scan(&msg.ID, &msg.From, &msg.FromName, &msg.Text, &msg.Type, &msg.Timestamp, &msg.IsGroup, &msg.IsFromMe, &msg.PhoneNumber)
		if err != nil {
			log.Printf("Failed to scan message: %v", err)
			continue
		}
		messages = append(messages, msg)
	}

	// Reverse to get chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// DeleteOldMessages deletes messages older than a certain timestamp
func DeleteOldMessages(db *sql.DB, beforeTimestamp int64) error {
	query := `DELETE FROM messages WHERE timestamp < ?`
	_, err := db.Exec(query, beforeTimestamp)
	if err != nil {
		return fmt.Errorf("failed to delete old messages: %w", err)
	}
	return nil
}
