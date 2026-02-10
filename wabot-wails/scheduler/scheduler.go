package scheduler

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"wabot-wails/whatsapp"

	_ "github.com/mattn/go-sqlite3"
)

// ScheduledTask represents a scheduled message or status
type ScheduledTask struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`      // "message" or "status"
	Recipient   string `json:"recipient"` // JID for message, empty for status
	Message     string `json:"message"`
	ScheduledAt int64  `json:"scheduledAt"` // Unix timestamp
	Status      string `json:"status"`      // "pending", "sent", "failed"
	CreatedAt   int64  `json:"createdAt"`
	ErrorMsg    string `json:"errorMsg,omitempty"`
}

// Scheduler manages scheduled tasks
type Scheduler struct {
	db       *sql.DB
	waClient *whatsapp.WAClient
	ticker   *time.Ticker
	stopChan chan bool
}

// NewScheduler creates a new scheduler
func NewScheduler(dbPath string, waClient *whatsapp.WAClient) (*Scheduler, error) {
	// Open database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create table if not exists
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS scheduled_tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL CHECK(type IN ('message', 'status')),
		recipient TEXT,
		message TEXT NOT NULL,
		scheduled_at INTEGER NOT NULL,
		status TEXT DEFAULT 'pending' CHECK(status IN ('pending', 'sent', 'failed')),
		created_at INTEGER NOT NULL,
		error_message TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_scheduled_at ON scheduled_tasks(scheduled_at);
	CREATE INDEX IF NOT EXISTS idx_status ON scheduled_tasks(status);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &Scheduler{
		db:       db,
		waClient: waClient,
		stopChan: make(chan bool),
	}, nil
}

// Start begins the scheduler loop
func (s *Scheduler) Start() {
	// Check every 30 seconds
	s.ticker = time.NewTicker(30 * time.Second)

	go func() {
		log.Println("Scheduler started")
		for {
			select {
			case <-s.ticker.C:
				s.checkAndExecuteTasks()
			case <-s.stopChan:
				log.Println("Scheduler stopped")
				return
			}
		}
	}()
}

// Stop stops the scheduler
func (s *Scheduler) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.stopChan <- true
	if s.db != nil {
		s.db.Close()
	}
}

// AddTask adds a new scheduled task
func (s *Scheduler) AddTask(task ScheduledTask) (int64, error) {
	task.CreatedAt = time.Now().Unix()
	task.Status = "pending"

	result, err := s.db.Exec(`
		INSERT INTO scheduled_tasks (type, recipient, message, scheduled_at, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, task.Type, task.Recipient, task.Message, task.ScheduledAt, task.Status, task.CreatedAt)

	if err != nil {
		return 0, fmt.Errorf("failed to insert task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	log.Printf("Added scheduled task: ID=%d, Type=%s, ScheduledAt=%s", id, task.Type, time.Unix(task.ScheduledAt, 0))
	return id, nil
}

// GetTasks returns all scheduled tasks
func (s *Scheduler) GetTasks() ([]ScheduledTask, error) {
	rows, err := s.db.Query(`
		SELECT id, type, recipient, message, scheduled_at, status, created_at, COALESCE(error_message, '')
		FROM scheduled_tasks
		ORDER BY scheduled_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query tasks: %w", err)
	}
	defer rows.Close()

	tasks := []ScheduledTask{}
	for rows.Next() {
		var task ScheduledTask
		err := rows.Scan(&task.ID, &task.Type, &task.Recipient, &task.Message, &task.ScheduledAt, &task.Status, &task.CreatedAt, &task.ErrorMsg)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// DeleteTask deletes a scheduled task
func (s *Scheduler) DeleteTask(id int64) error {
	_, err := s.db.Exec("DELETE FROM scheduled_tasks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	log.Printf("Deleted scheduled task: ID=%d", id)
	return nil
}

// checkAndExecuteTasks checks for due tasks and executes them
func (s *Scheduler) checkAndExecuteTasks() {
	now := time.Now().Unix()

	// Get pending tasks that are due
	rows, err := s.db.Query(`
		SELECT id, type, recipient, message
		FROM scheduled_tasks
		WHERE status = 'pending' AND scheduled_at <= ?
		ORDER BY scheduled_at ASC
	`, now)
	if err != nil {
		log.Printf("Failed to query due tasks: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var taskType, recipient, message string

		err := rows.Scan(&id, &taskType, &recipient, &message)
		if err != nil {
			log.Printf("Failed to scan task: %v", err)
			continue
		}

		// Execute task
		s.executeTask(id, taskType, recipient, message)
	}
}

// executeTask executes a single task
func (s *Scheduler) executeTask(id int64, taskType, recipient, message string) {
	log.Printf("Executing task: ID=%d, Type=%s", id, taskType)

	var err error

	if taskType == "message" {
		// Parse JID
		jid, parseErr := whatsapp.ParseJID(recipient)
		if parseErr != nil {
			err = parseErr
		} else {
			err = s.waClient.SendMessage(jid, message)
		}
	} else if taskType == "status" {
		err = s.waClient.SendStatus(message)
	}

	// Update task status
	if err != nil {
		log.Printf("Failed to execute task %d: %v", id, err)
		_, updateErr := s.db.Exec(`
			UPDATE scheduled_tasks
			SET status = 'failed', error_message = ?
			WHERE id = ?
		`, err.Error(), id)
		if updateErr != nil {
			log.Printf("Failed to update task status: %v", updateErr)
		}
	} else {
		log.Printf("Successfully executed task %d", id)
		_, updateErr := s.db.Exec(`
			UPDATE scheduled_tasks
			SET status = 'sent'
			WHERE id = ?
		`, id)
		if updateErr != nil {
			log.Printf("Failed to update task status: %v", updateErr)
		}
	}
}
