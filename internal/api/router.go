package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/colin/ibs-tracker/internal/database"
	"github.com/gorilla/mux"
)

type API struct {
	DB            *sql.DB
	FoodStore     *database.FoodStore
	SymptomStore  *database.SymptomStore
	AnalysisStore *database.AnalysisStore
}

func NewRouter(db *sql.DB) *mux.Router {
	api := &API{
		DB:            db,
		FoodStore:     database.NewFoodStore(db),
		SymptomStore:  database.NewSymptomStore(db),
		AnalysisStore: database.NewAnalysisStore(db),
	}
	router := mux.NewRouter()

	// CORS middleware
	router.Use(corsMiddleware)

	// Health check
	router.HandleFunc("/health", api.healthCheck).Methods("GET")

	// API v1 routes
	v1 := router.PathPrefix("/api/v1").Subrouter()

	// User routes
	v1.HandleFunc("/users", api.createUser).Methods("POST")
	v1.HandleFunc("/users/{id}", api.getUser).Methods("GET")

	// Food log routes
	v1.HandleFunc("/foods", api.createFoodLog).Methods("POST", "OPTIONS")
	v1.HandleFunc("/foods", api.getFoodLogs).Methods("GET", "OPTIONS")
	v1.HandleFunc("/foods/{id}", api.getFoodLog).Methods("GET", "OPTIONS")
	v1.HandleFunc("/foods/{id}", api.updateFoodLog).Methods("PUT", "OPTIONS")
	v1.HandleFunc("/foods/{id}", api.deleteFoodLog).Methods("DELETE", "OPTIONS")

	// Symptom log routes
	v1.HandleFunc("/symptoms", api.createSymptomLog).Methods("POST", "OPTIONS")
	v1.HandleFunc("/symptoms", api.getSymptomLogs).Methods("GET", "OPTIONS")
	v1.HandleFunc("/symptoms/{id}", api.getSymptomLog).Methods("GET", "OPTIONS")
	v1.HandleFunc("/symptoms/{id}", api.updateSymptomLog).Methods("PUT", "OPTIONS")
	v1.HandleFunc("/symptoms/{id}", api.deleteSymptomLog).Methods("DELETE", "OPTIONS")

	// Analysis routes
	v1.HandleFunc("/analysis/triggers", api.getTriggerAnalysis).Methods("GET")
	v1.HandleFunc("/analysis/correlations", api.getCorrelations).Methods("GET")

	return router
}

func (api *API) healthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
