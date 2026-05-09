package utils

import (
	"encoding/json"
	"net/http"
)

// ExtractToken extracts the Bearer token from the Authorization header.
func ExtractToken(r *http.Request) string {
	token := r.Header.Get("Authorization")
	if token == "" {
		return ""
	}
	// Strip "Bearer " prefix if present.
	if len(token) > 7 && token[:7] == "Bearer " {
		return token[7:]
	}
	return token
}

// R is the unified response body structure.
type R struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// If encoding fails, we can't write a JSON error response.
		// Just log it - the caller should have already set the status code.
		http.Error(w, `{"success":false,"error":"internal error"}`, http.StatusInternalServerError)
	}
}

// RespOK returns a success response with HTTP 200.
func RespOK(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, R{Code: 200, Message: "success", Data: data})
}

// RespOKStatus returns a success response with custom HTTP status code.
func RespOKStatus(w http.ResponseWriter, httpStatus int, data interface{}) {
	WriteJSON(w, httpStatus, R{Code: httpStatus, Message: "success", Data: data})
}

// RespFail returns a failure response.
func RespFail(w http.ResponseWriter, httpStatus int, message string) {
	WriteJSON(w, httpStatus, R{Code: httpStatus, Message: message, Data: nil})
}
