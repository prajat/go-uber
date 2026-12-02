package main

import (
	"encoding/json"
	"net/http"

	"github.com/prajat/go-uber/shared/contracts"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	var reqBody previewTripRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	// validation
	if reqBody.UserID == "" {
		http.Error(w, "user ID is required", http.StatusBadRequest)
		return
	}

	// TODO: call trip service

	resp := contracts.APIResponse{}
	if err := writeJSON(w, http.StatusCreated, resp); err != nil {
		http.Error(w, "creation failed", http.StatusInternalServerError)
		return
	}
}
