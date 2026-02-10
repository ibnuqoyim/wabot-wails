package ai

import (
	"database/sql"
	"fmt"
	"strings"
)

// KnowledgeBase manages keyword-based knowledge from database
type KnowledgeBase struct {
	db *sql.DB
}

// NewKnowledgeBase creates a new knowledge base with database
func NewKnowledgeBase(dbPath string) (*KnowledgeBase, error) {
	db, err := InitKnowledgeDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize knowledge DB: %w", err)
	}

	return &KnowledgeBase{
		db: db,
	}, nil
}

// FindRelevantContext searches database for matching keywords
func (kb *KnowledgeBase) FindRelevantContext(message string) string {
	if kb.db == nil {
		return ""
	}

	messageLower := strings.ToLower(message)

	// Get all keywords
	keywords, err := GetAllKeywords(kb.db)
	if err != nil {
		return ""
	}

	var contexts []string
	seenFiles := make(map[int]bool)

	// Check each keyword
	for _, kw := range keywords {
		if strings.Contains(messageLower, strings.ToLower(kw.Keyword)) {
			// Get files for this keyword
			files, err := GetFilesForKeyword(kb.db, kw.Keyword)
			if err != nil {
				continue
			}

			// Add unique file contents
			for _, file := range files {
				if !seenFiles[file.ID] {
					contexts = append(contexts, file.Content)
					seenFiles[file.ID] = true
				}
			}
		}
	}

	if len(contexts) > 0 {
		return strings.Join(contexts, "\n\n---\n\n")
	}

	return ""
}

// GetDB returns the database connection
func (kb *KnowledgeBase) GetDB() *sql.DB {
	return kb.db
}
