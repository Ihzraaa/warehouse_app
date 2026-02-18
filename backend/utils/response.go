package utils

import (
	"encoding/json"
	"net/http"

	"backend/models"
)

func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func RespondSuccess(w http.ResponseWriter, status int, message string, data interface{}) {
	response := models.Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	RespondJSON(w, status, response)
}

func RespondWithMeta(w http.ResponseWriter, status int, message string, data interface{}, page, limit, total int) {
	response := models.Response{
		Success: true,
		Message: message,
		Data:    data,
		Meta: &models.Meta{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}
	RespondJSON(w, status, response)
}

func RespondError(w http.ResponseWriter, status int, message string) {
	response := models.ErrorResponse{
		Success: false,
		Message: message,
	}
	RespondJSON(w, status, response)
}
