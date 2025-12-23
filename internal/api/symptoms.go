package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/colin/ibs-tracker/internal/models"
	"github.com/gorilla/mux"
)

func (api *API) createSymptomLog(w http.ResponseWriter, r *http.Request) {
	var symptomLog models.SymptomLog
	if err := json.NewDecoder(r.Body).Decode(&symptomLog); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if symptomLog.Timestamp.IsZero() {
		symptomLog.Timestamp = time.Now()
	}

	if symptomLog.Severity < 1 || symptomLog.Severity > 10 {
		respondError(w, http.StatusBadRequest, "Severity must be between 1 and 10")
		return
	}

	if err := api.SymptomStore.Create(&symptomLog); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to create symptom log")
		return
	}

	respondJSON(w, http.StatusCreated, symptomLog)
}

func (api *API) getSymptomLogs(w http.ResponseWriter, r *http.Request) {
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

	symptomLogs, err := api.SymptomStore.List(userID, startDate, endDate, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to fetch symptom logs")
		return
	}

	respondJSON(w, http.StatusOK, symptomLogs)
}

func (api *API) getSymptomLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	symptomLogID := vars["id"]

	symptomLog, err := api.SymptomStore.GetByID(symptomLogID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondError(w, http.StatusNotFound, "Symptom log not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to fetch symptom log")
		return
	}

	respondJSON(w, http.StatusOK, symptomLog)
}

func (api *API) updateSymptomLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	symptomLogID := vars["id"]

	var symptomLog models.SymptomLog
	if err := json.NewDecoder(r.Body).Decode(&symptomLog); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	symptomLog.ID = symptomLogID

	if symptomLog.Severity < 1 || symptomLog.Severity > 10 {
		respondError(w, http.StatusBadRequest, "Severity must be between 1 and 10")
		return
	}

	if err := api.SymptomStore.Update(&symptomLog); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to update symptom log")
		return
	}

	respondJSON(w, http.StatusOK, symptomLog)
}

func (api *API) deleteSymptomLog(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	symptomLogID := vars["id"]

	if err := api.SymptomStore.Delete(symptomLogID); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to delete symptom log")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Symptom log deleted successfully"})
}
