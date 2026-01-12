package utils

import (
	"net/http"
	"project/views"
	"encoding/json"
)

func ValidateRequest(w http.ResponseWriter, r *http.Request, req interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		SendError(w, "Invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func ValidateRequiredFields(w http.ResponseWriter, fields map[string]string) bool {
	for field, value := range fields {
		if value == "" {
			SendError(w, field+" is required", http.StatusBadRequest)
			return false
		}
	}
	return true
}
