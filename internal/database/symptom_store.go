package database

import (
	"database/sql"
	"time"

	"github.com/colin/ibs-tracker/internal/models"
	"github.com/google/uuid"
)

type SymptomStore struct {
	DB *sql.DB
}

func NewSymptomStore(db *sql.DB) *SymptomStore {
	return &SymptomStore{DB: db}
}

func (s *SymptomStore) Create(symptomLog *models.SymptomLog) error {
	symptomLog.ID = uuid.New().String()
	symptomLog.CreatedAt = time.Now()
	symptomLog.UpdatedAt = time.Now()

	// Allow NULL user_id for now (no auth)
	var userID *string
	if symptomLog.UserID != "" {
		userID = &symptomLog.UserID
	}

	query := `
		INSERT INTO symptom_logs (id, user_id, timestamp, symptom_type, severity, location, duration, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := s.DB.Exec(query, symptomLog.ID, userID, symptomLog.Timestamp, symptomLog.SymptomType,
		symptomLog.Severity, symptomLog.Location, symptomLog.Duration, symptomLog.Notes, symptomLog.CreatedAt, symptomLog.UpdatedAt)
	return err
}

func (s *SymptomStore) GetByID(id string) (*models.SymptomLog, error) {
	symptomLog := &models.SymptomLog{}

	query := `
		SELECT id, COALESCE(user_id::text, ''), timestamp, symptom_type, severity, location, duration, notes, created_at, updated_at
		FROM symptom_logs
		WHERE id = $1
	`
	err := s.DB.QueryRow(query, id).Scan(
		&symptomLog.ID, &symptomLog.UserID, &symptomLog.Timestamp, &symptomLog.SymptomType,
		&symptomLog.Severity, &symptomLog.Location, &symptomLog.Duration, &symptomLog.Notes,
		&symptomLog.CreatedAt, &symptomLog.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return symptomLog, nil
}

func (s *SymptomStore) List(userID string, startDate, endDate time.Time, limit, offset int) ([]models.SymptomLog, error) {
	var query string
	var rows *sql.Rows
	var err error

	if userID == "" {
		// No user filter - get all
		query = `
			SELECT id, COALESCE(user_id::text, ''), timestamp, symptom_type, severity, location, duration, notes, created_at, updated_at
			FROM symptom_logs
			WHERE timestamp >= $1
			AND timestamp <= $2
			ORDER BY timestamp DESC
			LIMIT $3 OFFSET $4
		`
		rows, err = s.DB.Query(query, startDate, endDate, limit, offset)
	} else {
		// Filter by user_id
		query = `
			SELECT id, COALESCE(user_id::text, ''), timestamp, symptom_type, severity, location, duration, notes, created_at, updated_at
			FROM symptom_logs
			WHERE user_id = $1
			AND timestamp >= $2
			AND timestamp <= $3
			ORDER BY timestamp DESC
			LIMIT $4 OFFSET $5
		`
		rows, err = s.DB.Query(query, userID, startDate, endDate, limit, offset)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symptomLogs []models.SymptomLog
	for rows.Next() {
		var symptomLog models.SymptomLog
		err := rows.Scan(
			&symptomLog.ID, &symptomLog.UserID, &symptomLog.Timestamp, &symptomLog.SymptomType,
			&symptomLog.Severity, &symptomLog.Location, &symptomLog.Duration, &symptomLog.Notes,
			&symptomLog.CreatedAt, &symptomLog.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		symptomLogs = append(symptomLogs, symptomLog)
	}

	return symptomLogs, nil
}

func (s *SymptomStore) Update(symptomLog *models.SymptomLog) error {
	symptomLog.UpdatedAt = time.Now()

	query := `
		UPDATE symptom_logs
		SET timestamp = $1, symptom_type = $2, severity = $3, location = $4, duration = $5, notes = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := s.DB.Exec(query, symptomLog.Timestamp, symptomLog.SymptomType, symptomLog.Severity,
		symptomLog.Location, symptomLog.Duration, symptomLog.Notes, symptomLog.UpdatedAt, symptomLog.ID)
	return err
}

func (s *SymptomStore) Delete(id string) error {
	query := `DELETE FROM symptom_logs WHERE id = $1`
	_, err := s.DB.Exec(query, id)
	return err
}
