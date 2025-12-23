package database

import (
	"database/sql"
	"time"
)

type AnalysisStore struct {
	DB *sql.DB
}

func NewAnalysisStore(db *sql.DB) *AnalysisStore {
	return &AnalysisStore{DB: db}
}

type TriggerAnalysis struct {
	IngredientName     string  `json:"ingredient_name"`
	IngredientCategory string  `json:"ingredient_category"`
	TotalOccurrences   int     `json:"total_occurrences"`
	SymptomsFollowing  int     `json:"symptoms_following"`
	TriggerScore       float64 `json:"trigger_score"`
	AverageSeverity    float64 `json:"average_severity"`
	CommonSymptomType  string  `json:"common_symptom_type"`
}

type Correlation struct {
	FoodLogID       string    `json:"food_log_id"`
	FoodDescription string    `json:"food_description"`
	FoodTimestamp   time.Time `json:"food_timestamp"`
	SymptomLogID    string    `json:"symptom_log_id"`
	SymptomType     string    `json:"symptom_type"`
	SymptomSeverity int       `json:"symptom_severity"`
	SymptomTimestamp time.Time `json:"symptom_timestamp"`
	TimeDifference  int       `json:"time_difference_minutes"`
}

// GetTriggerAnalysis identifies potential food triggers by analyzing correlations
// between ingredients and symptoms within a time window (2-48 hours)
func (s *AnalysisStore) GetTriggerAnalysis(userID string, minOccurrences int, timeWindowHours int) ([]TriggerAnalysis, error) {
	query := `
		WITH food_symptom_correlations AS (
			SELECT 
				i.name AS ingredient_name,
				i.category AS ingredient_category,
				f.id AS food_log_id,
				f.timestamp AS food_timestamp,
				s.id AS symptom_log_id,
				s.severity AS symptom_severity,
				s.symptom_type,
				EXTRACT(EPOCH FROM (s.timestamp - f.timestamp)) / 3600 AS hours_diff
			FROM ingredients i
			JOIN food_logs f ON i.food_log_id = f.id
			LEFT JOIN symptom_logs s ON 
				($1 = '' OR (f.user_id IS NULL OR f.user_id::text = $1)) AND
				($1 = '' OR (s.user_id IS NULL OR s.user_id::text = $1)) AND
				s.timestamp > f.timestamp AND
				EXTRACT(EPOCH FROM (s.timestamp - f.timestamp)) / 3600 <= $2
			WHERE ($1 = '' OR f.user_id IS NULL OR f.user_id::text = $1)
		),
		ingredient_stats AS (
			SELECT 
				ingredient_name,
				ingredient_category,
				COUNT(DISTINCT food_log_id) AS total_occurrences,
				COUNT(DISTINCT CASE WHEN symptom_log_id IS NOT NULL THEN symptom_log_id END) AS symptoms_following,
				AVG(CASE WHEN symptom_severity IS NOT NULL THEN symptom_severity ELSE 0 END) AS avg_severity,
				MODE() WITHIN GROUP (ORDER BY symptom_type) AS common_symptom
			FROM food_symptom_correlations
			GROUP BY ingredient_name, ingredient_category
			HAVING COUNT(DISTINCT food_log_id) >= $3
		)
		SELECT 
			ingredient_name,
			ingredient_category,
			total_occurrences,
			symptoms_following,
			CASE 
				WHEN total_occurrences > 0 THEN 
					(symptoms_following::float / total_occurrences::float) * 100
				ELSE 0 
			END AS trigger_score,
			COALESCE(avg_severity, 0) AS average_severity,
			COALESCE(common_symptom, 'none') AS common_symptom_type
		FROM ingredient_stats
		ORDER BY trigger_score DESC, average_severity DESC
	`

	rows, err := s.DB.Query(query, userID, timeWindowHours, minOccurrences)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TriggerAnalysis
	for rows.Next() {
		var ta TriggerAnalysis
		err := rows.Scan(
			&ta.IngredientName,
			&ta.IngredientCategory,
			&ta.TotalOccurrences,
			&ta.SymptomsFollowing,
			&ta.TriggerScore,
			&ta.AverageSeverity,
			&ta.CommonSymptomType,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, ta)
	}

	return results, nil
}

// GetCorrelations returns detailed correlations between food logs and symptoms
func (s *AnalysisStore) GetCorrelations(userID string, startDate, endDate time.Time, timeWindowHours int) ([]Correlation, error) {
	query := `
		SELECT 
			f.id AS food_log_id,
			f.description AS food_description,
			f.timestamp AS food_timestamp,
			s.id AS symptom_log_id,
			s.symptom_type,
			s.severity AS symptom_severity,
			s.timestamp AS symptom_timestamp,
			EXTRACT(EPOCH FROM (s.timestamp - f.timestamp)) / 60 AS time_diff_minutes
		FROM food_logs f
		JOIN symptom_logs s ON 
			($1 = '' OR (f.user_id IS NULL OR f.user_id::text = $1)) AND
			($1 = '' OR (s.user_id IS NULL OR s.user_id::text = $1)) AND
			s.timestamp > f.timestamp AND
			EXTRACT(EPOCH FROM (s.timestamp - f.timestamp)) / 3600 <= $4
		WHERE 
			($1 = '' OR f.user_id IS NULL OR f.user_id::text = $1) AND
			f.timestamp >= $2 AND
			f.timestamp <= $3
		ORDER BY f.timestamp DESC, s.timestamp ASC
	`

	rows, err := s.DB.Query(query, userID, startDate, endDate, timeWindowHours)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Correlation
	for rows.Next() {
		var c Correlation
		var timeDiffMinutes float64
		err := rows.Scan(
			&c.FoodLogID,
			&c.FoodDescription,
			&c.FoodTimestamp,
			&c.SymptomLogID,
			&c.SymptomType,
			&c.SymptomSeverity,
			&c.SymptomTimestamp,
			&timeDiffMinutes,
		)
		if err != nil {
			return nil, err
		}
		c.TimeDifference = int(timeDiffMinutes)
		results = append(results, c)
	}

	return results, nil
}
