package api

import (
	"log"
	"net/http"
	"strconv"
	"time"
)

func (api *API) getTriggerAnalysis(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	
	minOccurrences := 2
	if minStr := r.URL.Query().Get("min_occurrences"); minStr != "" {
		if parsed, err := strconv.Atoi(minStr); err == nil && parsed > 0 {
			minOccurrences = parsed
		}
	}

	timeWindowHours := 48
	if windowStr := r.URL.Query().Get("time_window_hours"); windowStr != "" {
		if parsed, err := strconv.Atoi(windowStr); err == nil && parsed > 0 {
			timeWindowHours = parsed
		}
	}

	results, err := api.AnalysisStore.GetTriggerAnalysis(userID, minOccurrences, timeWindowHours)
	if err != nil {
		log.Printf("Error getting trigger analysis: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to analyze triggers")
		return
	}

	respondJSON(w, http.StatusOK, results)
}

func (api *API) getCorrelations(w http.ResponseWriter, r *http.Request) {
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

	timeWindowHours := 48
	if windowStr := r.URL.Query().Get("time_window_hours"); windowStr != "" {
		if parsed, err := strconv.Atoi(windowStr); err == nil && parsed > 0 {
			timeWindowHours = parsed
		}
	}

	results, err := api.AnalysisStore.GetCorrelations(userID, startDate, endDate, timeWindowHours)
	if err != nil {
		log.Printf("Error getting correlations: %v", err)
		respondError(w, http.StatusInternalServerError, "Failed to calculate correlations")
		return
	}

	respondJSON(w, http.StatusOK, results)
}
