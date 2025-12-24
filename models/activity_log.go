package models

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ActivityLog represents a log entry for an action
type ActivityLog struct {
	ID            int                    `json:"id"`
	TransactionID string                 `json:"transactionId"` // Unique ID untuk trace request
	Timestamp     time.Time              `json:"timestamp"`
	Action        string                 `json:"action"`     // CREATE, UPDATE, DELETE, READ
	Resource      string                 `json:"resource"`   // students, stats, etc.
	Method        string                 `json:"method"`     // GET, POST, PUT, DELETE
	Path          string                 `json:"path"`       // /api/students/1
	Status        string                 `json:"status"`     // success, error
	StatusCode    int                    `json:"statusCode"` // 200, 201, 400, 404, etc.
	Payload       map[string]interface{} `json:"payload"`    // Request payload
	Response      map[string]interface{} `json:"response"`   // Response data
	Error         string                 `json:"error"`      // Error message if any
	Duration      int64                  `json:"duration"`   // Request duration in milliseconds
	IPAddress     string                 `json:"ipAddress"`  // Client IP address
	UserAgent     string                 `json:"userAgent"`  // Client user agent
}

// In-memory storage for activity logs
var (
	activityLogs   []ActivityLog
	nextLogID      int = 1
	activityLogsMu sync.RWMutex
	logFilePath    = "logs/activity.log"
)

// Initialize log directory
func init() {
	// Create logs directory if it doesn't exist
	logDir := filepath.Dir(logFilePath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Warning: Failed to create log directory: %v\n", err)
	}
}

// CreateActivityLog adds a new activity log entry
func CreateActivityLog(log ActivityLog) ActivityLog {
	activityLogsMu.Lock()
	defer activityLogsMu.Unlock()

	log.ID = nextLogID
	nextLogID++
	log.Timestamp = time.Now()

	// Keep only last 1000 logs in memory to prevent memory issues
	if len(activityLogs) >= 1000 {
		activityLogs = activityLogs[1:]
	}

	activityLogs = append(activityLogs, log)

	// Persist to file asynchronously
	go persistLogToFile(log)

	return log
}

// persistLogToFile writes log entry to file
func persistLogToFile(log ActivityLog) {
	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error opening log file: %v\n", err)
		return
	}
	defer file.Close()

	// Convert log to JSON
	logJSON, err := json.Marshal(log)
	if err != nil {
		fmt.Printf("Error marshaling log: %v\n", err)
		return
	}

	// Write to file with newline
	if _, err := file.WriteString(string(logJSON) + "\n"); err != nil {
		fmt.Printf("Error writing to log file: %v\n", err)
	}
}

// GetAllActivityLogs returns all activity logs (newest first)
func GetAllActivityLogs() []ActivityLog {
	activityLogsMu.RLock()
	defer activityLogsMu.RUnlock()

	// Return logs in reverse order (newest first)
	reversed := make([]ActivityLog, len(activityLogs))
	for i, log := range activityLogs {
		reversed[len(activityLogs)-1-i] = log
	}
	return reversed
}

// GetActivityLogsByAction returns logs filtered by action
func GetActivityLogsByAction(action string) []ActivityLog {
	activityLogsMu.RLock()
	defer activityLogsMu.RUnlock()

	var filtered []ActivityLog
	for i := len(activityLogs) - 1; i >= 0; i-- {
		if activityLogs[i].Action == action {
			filtered = append(filtered, activityLogs[i])
		}
	}
	return filtered
}

// GetActivityLogsByStatus returns logs filtered by status
func GetActivityLogsByStatus(status string) []ActivityLog {
	activityLogsMu.RLock()
	defer activityLogsMu.RUnlock()

	var filtered []ActivityLog
	for i := len(activityLogs) - 1; i >= 0; i-- {
		if activityLogs[i].Status == status {
			filtered = append(filtered, activityLogs[i])
		}
	}
	return filtered
}

// GetActivityLogByTransactionID returns log by transaction ID
func GetActivityLogByTransactionID(transactionID string) *ActivityLog {
	activityLogsMu.RLock()
	defer activityLogsMu.RUnlock()

	for i := range activityLogs {
		if activityLogs[i].TransactionID == transactionID {
			return &activityLogs[i]
		}
	}
	return nil
}

// ClearActivityLogs clears all activity logs
func ClearActivityLogs() {
	activityLogsMu.Lock()
	defer activityLogsMu.Unlock()

	activityLogs = []ActivityLog{}
	nextLogID = 1
}
