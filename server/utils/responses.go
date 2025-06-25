package responses

import (
	"encoding/json"
	"net/http"
)

// Response represents a standard API response structure
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SendJSON sends a JSON response with the given status code and response data
func SendJSON(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

// SendSuccess sends a success response
func SendSuccess(w http.ResponseWriter, data interface{}) {
	response := Response{
		Status:  "success",
		Message: "Request was successful",
		Data:    data,
	}
	SendJSON(w, http.StatusOK, response)
}

// SendError sends an error response
func SendError(w http.ResponseWriter, status int, message string) {
	response := Response{
		Status:  "error",
		Message: message,
	}
	SendJSON(w, status, response)
}