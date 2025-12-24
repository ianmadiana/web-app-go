package handlers

import (
	"encoding/json"
	"net/http"
	"web-app-go/models"
)

// GetAllActivityLogs handles GET /api/logs
func GetAllActivityLogs(w http.ResponseWriter, r *http.Request) {
	// Check for query parameters
	action := r.URL.Query().Get("action")
	status := r.URL.Query().Get("status")
	transactionID := r.URL.Query().Get("transactionId")

	var logs []models.ActivityLog

	// Filter by transaction ID if provided
	if transactionID != "" {
		log := models.GetActivityLogByTransactionID(transactionID)
		if log != nil {
			logs = []models.ActivityLog{*log}
		} else {
			logs = []models.ActivityLog{}
		}
	} else if action != "" {
		logs = models.GetActivityLogsByAction(action)
	} else if status != "" {
		logs = models.GetActivityLogsByStatus(status)
	} else {
		logs = models.GetAllActivityLogs()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// ClearActivityLogs handles DELETE /api/logs
func ClearActivityLogs(w http.ResponseWriter, r *http.Request) {
	models.ClearActivityLogs()
	w.WriteHeader(http.StatusNoContent)
}
