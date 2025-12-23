package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/colin/ibs-tracker/internal/models"
	"github.com/google/uuid"
)

type FoodStore struct {
	DB *sql.DB
}

func NewFoodStore(db *sql.DB) *FoodStore {
	return &FoodStore{DB: db}
}

func (s *FoodStore) Create(foodLog *models.FoodLog) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	foodLog.ID = uuid.New().String()
	foodLog.CreatedAt = time.Now()
	foodLog.UpdatedAt = time.Now()

	// Allow NULL user_id for now (no auth)
	var userID *string
	if foodLog.UserID != "" {
		userID = &foodLog.UserID
	}

	query := `
		INSERT INTO food_logs (id, user_id, timestamp, meal_type, description, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = tx.Exec(query, foodLog.ID, userID, foodLog.Timestamp, foodLog.MealType, foodLog.Description, foodLog.Notes, foodLog.CreatedAt, foodLog.UpdatedAt)
	if err != nil {
		return err
	}

	// Insert ingredients
	for i := range foodLog.Ingredients {
		foodLog.Ingredients[i].ID = uuid.New().String()
		foodLog.Ingredients[i].FoodLogID = foodLog.ID

		ingredientQuery := `
			INSERT INTO ingredients (id, food_log_id, name, category, amount, unit, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`
		_, err = tx.Exec(ingredientQuery, foodLog.Ingredients[i].ID, foodLog.Ingredients[i].FoodLogID,
			foodLog.Ingredients[i].Name, foodLog.Ingredients[i].Category, foodLog.Ingredients[i].Amount,
			foodLog.Ingredients[i].Unit, time.Now())
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *FoodStore) GetByID(id string) (*models.FoodLog, error) {
	foodLog := &models.FoodLog{}

	query := `
		SELECT id, COALESCE(user_id::text, ''), timestamp, meal_type, description, notes, created_at, updated_at
		FROM food_logs
		WHERE id = $1
	`
	err := s.DB.QueryRow(query, id).Scan(
		&foodLog.ID, &foodLog.UserID, &foodLog.Timestamp, &foodLog.MealType,
		&foodLog.Description, &foodLog.Notes, &foodLog.CreatedAt, &foodLog.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Get ingredients
	ingredientsQuery := `
		SELECT id, food_log_id, name, category, amount, unit
		FROM ingredients
		WHERE food_log_id = $1
	`
	rows, err := s.DB.Query(ingredientsQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ingredient models.Ingredient
		err := rows.Scan(&ingredient.ID, &ingredient.FoodLogID, &ingredient.Name,
			&ingredient.Category, &ingredient.Amount, &ingredient.Unit)
		if err != nil {
			return nil, err
		}
		foodLog.Ingredients = append(foodLog.Ingredients, ingredient)
	}

	return foodLog, nil
}

func (s *FoodStore) List(userID string, startDate, endDate time.Time, limit, offset int) ([]models.FoodLog, error) {
	var query string
	var rows *sql.Rows
	var err error

	if userID == "" {
		// No user filter - get all
		query = `
			SELECT id, COALESCE(user_id::text, ''), timestamp, meal_type, description, notes, created_at, updated_at
			FROM food_logs
			WHERE timestamp >= $1
			AND timestamp <= $2
			ORDER BY timestamp DESC
			LIMIT $3 OFFSET $4
		`
		rows, err = s.DB.Query(query, startDate, endDate, limit, offset)
	} else {
		// Filter by user_id
		query = `
			SELECT id, COALESCE(user_id::text, ''), timestamp, meal_type, description, notes, created_at, updated_at
			FROM food_logs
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

	var foodLogs []models.FoodLog
	for rows.Next() {
		var foodLog models.FoodLog
		err := rows.Scan(
			&foodLog.ID, &foodLog.UserID, &foodLog.Timestamp, &foodLog.MealType,
			&foodLog.Description, &foodLog.Notes, &foodLog.CreatedAt, &foodLog.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}

		// Get ingredients for this food log
		ingredientsQuery := `
			SELECT id, food_log_id, name, category, amount, unit
			FROM ingredients
			WHERE food_log_id = $1
		`
		ingredientRows, err := s.DB.Query(ingredientsQuery, foodLog.ID)
		if err != nil {
			return nil, fmt.Errorf("ingredients query error for food_log_id=%s: %w", foodLog.ID, err)
		}

		for ingredientRows.Next() {
			var ingredient models.Ingredient
			err := ingredientRows.Scan(&ingredient.ID, &ingredient.FoodLogID, &ingredient.Name,
				&ingredient.Category, &ingredient.Amount, &ingredient.Unit)
			if err != nil {
				ingredientRows.Close()
				return nil, err
			}
			foodLog.Ingredients = append(foodLog.Ingredients, ingredient)
		}
		ingredientRows.Close()

		foodLogs = append(foodLogs, foodLog)
	}

	return foodLogs, nil
}

func (s *FoodStore) Update(foodLog *models.FoodLog) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	foodLog.UpdatedAt = time.Now()

	query := `
		UPDATE food_logs
		SET timestamp = $1, meal_type = $2, description = $3, notes = $4, updated_at = $5
		WHERE id = $6
	`
	_, err = tx.Exec(query, foodLog.Timestamp, foodLog.MealType, foodLog.Description, foodLog.Notes, foodLog.UpdatedAt, foodLog.ID)
	if err != nil {
		return err
	}

	// Delete existing ingredients
	_, err = tx.Exec("DELETE FROM ingredients WHERE food_log_id = $1", foodLog.ID)
	if err != nil {
		return err
	}

	// Insert new ingredients
	for i := range foodLog.Ingredients {
		foodLog.Ingredients[i].ID = uuid.New().String()
		foodLog.Ingredients[i].FoodLogID = foodLog.ID

		ingredientQuery := `
			INSERT INTO ingredients (id, food_log_id, name, category, amount, unit, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`
		_, err = tx.Exec(ingredientQuery, foodLog.Ingredients[i].ID, foodLog.Ingredients[i].FoodLogID,
			foodLog.Ingredients[i].Name, foodLog.Ingredients[i].Category, foodLog.Ingredients[i].Amount,
			foodLog.Ingredients[i].Unit, time.Now())
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *FoodStore) Delete(id string) error {
	query := `DELETE FROM food_logs WHERE id = $1`
	_, err := s.DB.Exec(query, id)
	return err
}
