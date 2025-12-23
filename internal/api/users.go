package api

import (
	"encoding/json"
	"net/http"

	"github.com/colin/ibs-tracker/internal/models"
	"github.com/gorilla/mux"
)

func (api *API) createUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// TODO: Validate user data
	// TODO: Hash password
	// TODO: Insert into database

	respondJSON(w, http.StatusCreated, user)
}

func (api *API) getUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// TODO: Fetch user from database

	respondJSON(w, http.StatusOK, map[string]string{"id": userID, "message": "User endpoint - TODO"})
}
