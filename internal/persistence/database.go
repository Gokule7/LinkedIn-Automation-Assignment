package persistence

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"
)

// Database handles data persistence
type Database struct {
	db     *sql.DB
	logger *logrus.Logger
}

// ConnectionRecord represents a connection request record
type ConnectionRecord struct {
	ID         int
	ProfileURL string
	Name       string
	Note       string
	SentAt     time.Time
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// MessageRecord represents a message record
type MessageRecord struct {
	ID            int
	ProfileURL    string
	RecipientName string
	Content       string
	SentAt        time.Time
	Status        string
	CreatedAt     time.Time
}

// NewDatabase creates a new database instance
func NewDatabase(dbPath string, logger *logrus.Logger) (*Database, error) {
	logger.Infof("Initializing database at: %s", dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	database := &Database{
		db:     db,
		logger: logger,
	}

	if err := database.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	logger.Info("Database initialized successfully")
	return database, nil
}

// initSchema creates database tables
func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS connections (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_url TEXT NOT NULL UNIQUE,
		name TEXT,
		note TEXT,
		sent_at DATETIME,
		status TEXT DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		profile_url TEXT NOT NULL,
		recipient_name TEXT,
		content TEXT NOT NULL,
		sent_at DATETIME,
		status TEXT DEFAULT 'sent',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS activity_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		action_type TEXT NOT NULL,
		profile_url TEXT,
		details TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_connections_profile_url ON connections(profile_url);
	CREATE INDEX IF NOT EXISTS idx_connections_status ON connections(status);
	CREATE INDEX IF NOT EXISTS idx_messages_profile_url ON messages(profile_url);
	CREATE INDEX IF NOT EXISTS idx_activity_log_timestamp ON activity_log(timestamp);
	`

	_, err := d.db.Exec(schema)
	return err
}

// SaveConnectionRequest saves a connection request
func (d *Database) SaveConnectionRequest(profileURL, name, note string) error {
	query := `
	INSERT INTO connections (profile_url, name, note, sent_at, status)
	VALUES (?, ?, ?, ?, ?)
	ON CONFLICT(profile_url) DO UPDATE SET
		note = excluded.note,
		sent_at = excluded.sent_at,
		updated_at = CURRENT_TIMESTAMP
	`

	_, err := d.db.Exec(query, profileURL, name, note, time.Now(), "pending")
	if err != nil {
		return fmt.Errorf("failed to save connection request: %w", err)
	}

	d.logger.Debugf("Saved connection request for: %s", profileURL)
	return nil
}

// UpdateConnectionStatus updates the status of a connection request
func (d *Database) UpdateConnectionStatus(profileURL, status string) error {
	query := `
	UPDATE connections
	SET status = ?, updated_at = CURRENT_TIMESTAMP
	WHERE profile_url = ?
	`

	_, err := d.db.Exec(query, status, profileURL)
	if err != nil {
		return fmt.Errorf("failed to update connection status: %w", err)
	}

	d.logger.Debugf("Updated connection status for %s to: %s", profileURL, status)
	return nil
}

// GetConnectionByURL retrieves a connection record by profile URL
func (d *Database) GetConnectionByURL(profileURL string) (*ConnectionRecord, error) {
	query := `
	SELECT id, profile_url, name, note, sent_at, status, created_at, updated_at
	FROM connections
	WHERE profile_url = ?
	`

	var record ConnectionRecord
	err := d.db.QueryRow(query, profileURL).Scan(
		&record.ID,
		&record.ProfileURL,
		&record.Name,
		&record.Note,
		&record.SentAt,
		&record.Status,
		&record.CreatedAt,
		&record.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}

	return &record, nil
}

// GetPendingConnections retrieves all pending connection requests
func (d *Database) GetPendingConnections() ([]ConnectionRecord, error) {
	query := `
	SELECT id, profile_url, name, note, sent_at, status, created_at, updated_at
	FROM connections
	WHERE status = 'pending'
	ORDER BY sent_at DESC
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending connections: %w", err)
	}
	defer rows.Close()

	var records []ConnectionRecord
	for rows.Next() {
		var record ConnectionRecord
		err := rows.Scan(
			&record.ID,
			&record.ProfileURL,
			&record.Name,
			&record.Note,
			&record.SentAt,
			&record.Status,
			&record.CreatedAt,
			&record.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

// GetConnectionStats returns connection statistics
func (d *Database) GetConnectionStats() (map[string]int, error) {
	query := `
	SELECT status, COUNT(*) as count
	FROM connections
	GROUP BY status
	`

	rows, err := d.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection stats: %w", err)
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats[status] = count
	}

	return stats, nil
}

// SaveMessage saves a message record
func (d *Database) SaveMessage(profileURL, recipientName, content string) error {
	query := `
	INSERT INTO messages (profile_url, recipient_name, content, sent_at, status)
	VALUES (?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, profileURL, recipientName, content, time.Now(), "sent")
	if err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	d.logger.Debugf("Saved message for: %s", profileURL)
	return nil
}

// GetMessageHistory retrieves message history for a profile
func (d *Database) GetMessageHistory(profileURL string) ([]MessageRecord, error) {
	query := `
	SELECT id, profile_url, recipient_name, content, sent_at, status, created_at
	FROM messages
	WHERE profile_url = ?
	ORDER BY sent_at DESC
	`

	rows, err := d.db.Query(query, profileURL)
	if err != nil {
		return nil, fmt.Errorf("failed to query message history: %w", err)
	}
	defer rows.Close()

	var records []MessageRecord
	for rows.Next() {
		var record MessageRecord
		err := rows.Scan(
			&record.ID,
			&record.ProfileURL,
			&record.RecipientName,
			&record.Content,
			&record.SentAt,
			&record.Status,
			&record.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

// GetRecentMessages retrieves recent messages
func (d *Database) GetRecentMessages(limit int) ([]MessageRecord, error) {
	query := `
	SELECT id, profile_url, recipient_name, content, sent_at, status, created_at
	FROM messages
	ORDER BY sent_at DESC
	LIMIT ?
	`

	rows, err := d.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent messages: %w", err)
	}
	defer rows.Close()

	var records []MessageRecord
	for rows.Next() {
		var record MessageRecord
		err := rows.Scan(
			&record.ID,
			&record.ProfileURL,
			&record.RecipientName,
			&record.Content,
			&record.SentAt,
			&record.Status,
			&record.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

// LogActivity logs an activity
func (d *Database) LogActivity(actionType, profileURL, details string) error {
	query := `
	INSERT INTO activity_log (action_type, profile_url, details, timestamp)
	VALUES (?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, actionType, profileURL, details, time.Now())
	if err != nil {
		return fmt.Errorf("failed to log activity: %w", err)
	}

	return nil
}

// GetTodayActivityCount returns the count of activities today
func (d *Database) GetTodayActivityCount(actionType string) (int, error) {
	query := `
	SELECT COUNT(*)
	FROM activity_log
	WHERE action_type = ? AND DATE(timestamp) = DATE('now')
	`

	var count int
	err := d.db.QueryRow(query, actionType).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get activity count: %w", err)
	}

	return count, nil
}

// GetHourlyActivityCount returns the count of activities in the last hour
func (d *Database) GetHourlyActivityCount(actionType string) (int, error) {
	query := `
	SELECT COUNT(*)
	FROM activity_log
	WHERE action_type = ? AND timestamp >= datetime('now', '-1 hour')
	`

	var count int
	err := d.db.QueryRow(query, actionType).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get hourly activity count: %w", err)
	}

	return count, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	d.logger.Info("Closing database connection")
	return d.db.Close()
}

// Backup creates a backup of the database
func (d *Database) Backup(backupPath string) error {
	d.logger.Infof("Creating database backup at: %s", backupPath)

	query := fmt.Sprintf("VACUUM INTO '%s'", backupPath)
	_, err := d.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	d.logger.Info("Database backup created successfully")
	return nil
}
