package models

import "time"

type FoodLog struct {
	ID          string       `json:"id" db:"id"`
	UserID      string       `json:"user_id" db:"user_id"`
	Timestamp   time.Time    `json:"timestamp" db:"timestamp"`
	MealType    string       `json:"meal_type" db:"meal_type"` // breakfast, lunch, dinner, snack
	Description string       `json:"description" db:"description"`
	Ingredients []Ingredient `json:"ingredients" db:"-"`
	Notes       string       `json:"notes" db:"notes"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at" db:"updated_at"`
}

type Ingredient struct {
	ID       string  `json:"id" db:"id"`
	FoodLogID string `json:"food_log_id" db:"food_log_id"`
	Name     string  `json:"name" db:"name"`
	Category string  `json:"category" db:"category"` // dairy, gluten, meat, vegetable, etc.
	Amount   float64 `json:"amount" db:"amount"`
	Unit     string  `json:"unit" db:"unit"`
}
