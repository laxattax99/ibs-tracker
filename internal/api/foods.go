package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/colin/ibs-tracker/internal/models"
	"github.com/gorilla/mux"
)

func (api *API) createFoodLog(w http.ResponseWriter, r *http.Request) {
	var foodLog models.FoodLog
	if err := json.NewDecoder(r.Body).Decode(&foodLog); err != nil {
		log.Printf("Error decoding food log: %v", err)
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	log.Printf("Creating food log: %+v", foodLog)

	if foodLog.Timestamp.IsZero() {
		foodLog.Timestamp = time.Now()
	}

	if err := api.FoodStore.Create(&foodLog); err != nil {
		log.Printf("Error creating food log: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to create food log")
		return
	}

	log.Printf("Successfully created food log with ID: %s", foodLog.ID)
	respondJSON(w, http.StatusCreated, foodLog)
}

func (api *API) getFoodLogs(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	
	startDate := time.Now().AddDate(0, 0, -30).UTC()
	if startStr := r.URL.Query().Get("start_date"); startStr != "" {
		if parsed, err := time.Parse(time.RFC3339, startStr); err == nil {
			startDate = parsed.UTC()
		}
	}

	endDate := time.Now().AddDate(0, 0, 1).UTC()
	if endStr := r.URL.Query().Get("end_date"); endStr != "" {
		if parsed, err := time.Parse(time.RFC3339, endStr); err == nil {
			endDate = parsed.UTC()
		}
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			limit = parsed
		}
	}

	offset := 0
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil {
			offset = parsed
		}
	}

	foodLogs, err := api.FoodStore.List(userID, startDate, endDate, limit, offset)
	if err != nil {
		log.Printf("Error fetching food logs: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to fetch food logs")
		return
	}

	respondJSON(w, http.StatusOK, foodLogs)
}

func (api *API) getFoodLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	foodLogID := vars["id"]

	foodLog, err := api.FoodStore.GetByID(foodLogID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, "Food log not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to fetch food log")
		return
	}

	respondJSON(w, http.StatusOK, foodLog)
}

func (api *API) updateFoodLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	foodLogID := vars["id"]

	var foodLog models.FoodLog
	if err := json.NewDecoder(r.Body).Decode(&foodLog); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	foodLog.ID = foodLogID

	if err := api.FoodStore.Update(&foodLog); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update food log")
		return
	}

	respondJSON(w, http.StatusOK, foodLog)
}

func (api *API) deleteFoodLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	foodLogID := vars["id"]

	if err := api.FoodStore.Delete(foodLogID); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete food log")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Food log deleted successfully"})
}
