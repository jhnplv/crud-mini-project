package utils

import (
	"encoding/json"
	"net/http"
)

// Struktur reponse standar API
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Page    int         `json:"page,omitempty"`
	Limit   int         `json:"limit,omitempty"`
}

// Reponse sukses
func SendJSONSuccess(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{
		Status:  "sukses",
		Message: message,
		Data:    data,
	})
}

// Response sukses pagination
func SendJSONPagination(w http.ResponseWriter, statusCode int, page int, limit int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "sukses",
		"page":   page,
		"limit":  limit,
		"data":   data,
	})
}

func SendJSONError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{
		Status:  "sukses",
		Message: message,
	})
}
