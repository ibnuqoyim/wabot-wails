package ai

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// KnowledgeFile represents a knowledge file
type KnowledgeFile struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Keyword represents a keyword
type Keyword struct {
	ID        int       `json:"id"`
	Keyword   string    `json:"keyword"`
	CreatedAt time.Time `json:"createdAt"`
}

// KeywordWithFiles represents a keyword with its associated files
type KeywordWithFiles struct {
	ID        int       `json:"id"`
	Keyword   string    `json:"keyword"`
	CreatedAt time.Time `json:"createdAt"`
	FileCount int       `json:"fileCount"`
}

// FileWithKeywords represents a file with its associated keywords
type FileWithKeywords struct {
	KnowledgeFile
	Keywords []string `json:"keywords"`
}

// InitKnowledgeDB initializes the knowledge database
func InitKnowledgeDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create tables
	schema := `
	CREATE TABLE IF NOT EXISTS knowledge_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS keywords (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		keyword TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS keyword_files (
		keyword_id INTEGER NOT NULL,
		file_id INTEGER NOT NULL,
		PRIMARY KEY (keyword_id, file_id),
		FOREIGN KEY (keyword_id) REFERENCES keywords(id) ON DELETE CASCADE,
		FOREIGN KEY (file_id) REFERENCES knowledge_files(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_keywords_keyword ON keywords(keyword);
	CREATE INDEX IF NOT EXISTS idx_keyword_files_keyword ON keyword_files(keyword_id);
	CREATE INDEX IF NOT EXISTS idx_keyword_files_file ON keyword_files(file_id);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	return db, nil
}

// SaveKnowledgeFile saves or updates a knowledge file
func SaveKnowledgeFile(db *sql.DB, file *KnowledgeFile) error {
	if file.ID == 0 {
		// Insert new file
		result, err := db.Exec(
			"INSERT INTO knowledge_files (name, content) VALUES (?, ?)",
			file.Name, file.Content,
		)
		if err != nil {
			return fmt.Errorf("failed to insert file: %w", err)
		}
		id, _ := result.LastInsertId()
		file.ID = int(id)
	} else {
		// Update existing file
		_, err := db.Exec(
			"UPDATE knowledge_files SET name = ?, content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
			file.Name, file.Content, file.ID,
		)
		if err != nil {
			return fmt.Errorf("failed to update file: %w", err)
		}
	}
	return nil
}

// GetKnowledgeFile retrieves a knowledge file by ID
func GetKnowledgeFile(db *sql.DB, id int) (*KnowledgeFile, error) {
	file := &KnowledgeFile{}
	err := db.QueryRow(
		"SELECT id, name, content, created_at, updated_at FROM knowledge_files WHERE id = ?",
		id,
	).Scan(&file.ID, &file.Name, &file.Content, &file.CreatedAt, &file.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	return file, nil
}

// GetAllKnowledgeFiles retrieves all knowledge files
func GetAllKnowledgeFiles(db *sql.DB) ([]KnowledgeFile, error) {
	rows, err := db.Query(
		"SELECT id, name, content, created_at, updated_at FROM knowledge_files ORDER BY name",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	files := []KnowledgeFile{}
	for rows.Next() {
		var file KnowledgeFile
		err := rows.Scan(&file.ID, &file.Name, &file.Content, &file.CreatedAt, &file.UpdatedAt)
		if err != nil {
			continue
		}
		files = append(files, file)
	}

	return files, nil
}

// DeleteKnowledgeFile deletes a knowledge file
func DeleteKnowledgeFile(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM knowledge_files WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// SaveKeyword saves a new keyword
func SaveKeyword(db *sql.DB, keyword string) (int, error) {
	result, err := db.Exec(
		"INSERT INTO keywords (keyword) VALUES (?)",
		keyword,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert keyword: %w", err)
	}
	id, _ := result.LastInsertId()
	return int(id), nil
}

// GetAllKeywords retrieves all keywords
func GetAllKeywords(db *sql.DB) ([]Keyword, error) {
	fmt.Println("GetAllKeywords")
	rows, err := db.Query(
		"SELECT id, keyword, created_at FROM keywords ORDER BY keyword",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query keywords: %w", err)
	}
	defer rows.Close()

	keywords := []Keyword{}
	for rows.Next() {
		var kw Keyword
		err := rows.Scan(&kw.ID, &kw.Keyword, &kw.CreatedAt)
		if err != nil {
			continue
		}
		keywords = append(keywords, kw)
	}

	return keywords, nil
}

// DeleteKeyword deletes a keyword
func DeleteKeyword(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM keywords WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete keyword: %w", err)
	}
	return nil
}

// LinkKeywordToFile creates a link between keyword and file
func LinkKeywordToFile(db *sql.DB, keywordID, fileID int) error {
	_, err := db.Exec(
		"INSERT OR IGNORE INTO keyword_files (keyword_id, file_id) VALUES (?, ?)",
		keywordID, fileID,
	)
	if err != nil {
		return fmt.Errorf("failed to link keyword to file: %w", err)
	}
	return nil
}

// UnlinkKeywordFromFile removes a link between keyword and file
func UnlinkKeywordFromFile(db *sql.DB, keywordID, fileID int) error {
	_, err := db.Exec(
		"DELETE FROM keyword_files WHERE keyword_id = ? AND file_id = ?",
		keywordID, fileID,
	)
	if err != nil {
		return fmt.Errorf("failed to unlink keyword from file: %w", err)
	}
	return nil
}

// GetFilesForKeyword retrieves all files associated with a keyword
func GetFilesForKeyword(db *sql.DB, keyword string) ([]KnowledgeFile, error) {
	rows, err := db.Query(`
		SELECT f.id, f.name, f.content, f.created_at, f.updated_at
		FROM knowledge_files f
		JOIN keyword_files kf ON f.id = kf.file_id
		JOIN keywords k ON kf.keyword_id = k.id
		WHERE k.keyword = ?
		ORDER BY f.name
	`, keyword)

	if err != nil {
		return nil, fmt.Errorf("failed to query files for keyword: %w", err)
	}
	defer rows.Close()

	files := []KnowledgeFile{}
	for rows.Next() {
		var file KnowledgeFile
		err := rows.Scan(&file.ID, &file.Name, &file.Content, &file.CreatedAt, &file.UpdatedAt)
		if err != nil {
			continue
		}
		files = append(files, file)
	}

	return files, nil
}

// GetKeywordsForFile retrieves all keywords associated with a file
func GetKeywordsForFile(db *sql.DB, fileID int) ([]Keyword, error) {
	rows, err := db.Query(`
		SELECT k.id, k.keyword, k.created_at
		FROM keywords k
		JOIN keyword_files kf ON k.id = kf.keyword_id
		WHERE kf.file_id = ?
		ORDER BY k.keyword
	`, fileID)

	if err != nil {
		return nil, fmt.Errorf("failed to query keywords for file: %w", err)
	}
	defer rows.Close()

	keywords := []Keyword{}
	for rows.Next() {
		var kw Keyword
		err := rows.Scan(&kw.ID, &kw.Keyword, &kw.CreatedAt)
		if err != nil {
			continue
		}
		keywords = append(keywords, kw)
	}

	return keywords, nil
}

// GetAllFilesWithKeywords retrieves all files with their keywords
func GetAllFilesWithKeywords(db *sql.DB) ([]FileWithKeywords, error) {
	files, err := GetAllKnowledgeFiles(db)
	if err != nil {
		return nil, err
	}

	result := []FileWithKeywords{}
	for _, file := range files {
		keywords, _ := GetKeywordsForFile(db, file.ID)
		keywordStrs := []string{}
		for _, kw := range keywords {
			keywordStrs = append(keywordStrs, kw.Keyword)
		}

		result = append(result, FileWithKeywords{
			KnowledgeFile: file,
			Keywords:      keywordStrs,
		})
	}

	return result, nil
}

// GetAllKeywordsWithFileCount retrieves all keywords with file counts
func GetAllKeywordsWithFileCount(db *sql.DB) ([]KeywordWithFiles, error) {
	fmt.Println("GetAllKeywordsWithFileCount called")

	rows, err := db.Query(`
		SELECT k.id, k.keyword, k.created_at, COUNT(kf.file_id) as file_count
		FROM keywords k
		LEFT JOIN keyword_files kf ON k.id = kf.keyword_id
		GROUP BY k.id
		ORDER BY k.keyword
	`)

	if err != nil {
		fmt.Printf("Query error: %v\n", err)
		return nil, fmt.Errorf("failed to query keywords with counts: %w", err)
	}
	defer rows.Close()

	keywords := []KeywordWithFiles{}
	rowCount := 0
	for rows.Next() {
		rowCount++
		var kw KeywordWithFiles
		err := rows.Scan(&kw.ID, &kw.Keyword, &kw.CreatedAt, &kw.FileCount)
		if err != nil {
			fmt.Printf("Scan error on row %d: %v\n", rowCount, err)
			continue
		}
		fmt.Printf("Scanned keyword: %+v\n", kw)
		keywords = append(keywords, kw)
	}

	fmt.Printf("Total rows scanned: %d, keywords returned: %d\n", rowCount, len(keywords))
	return keywords, nil
}
