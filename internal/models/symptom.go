package models

import "time"

type SymptomLog struct {
	ID          string    `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Timestamp   time.Time `json:"timestamp" db:"timestamp"`
	SymptomType string    `json:"symptom_type" db:"symptom_type"` // pain, bloating, diarrhea, constipation, nausea
	Severity    int       `json:"severity" db:"severity"`         // 1-10 scale
	Location    string    `json:"location" db:"location"`         // upper_left, lower_right, general, etc.
	Duration    int       `json:"duration" db:"duration"`         // in minutes
	Notes       string    `json:"notes" db:"notes"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
