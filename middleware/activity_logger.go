package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"web-app-go/models"

	"github.com/google/uuid"
)

// responseWriter wrapper to capture status code and response body
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
		body:           &bytes.Buffer{},
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

// ActivityLogger middleware logs all API activities
func ActivityLogger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only log API requests
		if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/logs" {
			next(w, r)
			return
		}

		// Generate unique transaction ID
		transactionID := uuid.New().String()

		// Add transaction ID to response header for client tracking
		w.Header().Set("X-Transaction-ID", transactionID)

		startTime := time.Now()

		// Read request body
		var requestBody []byte
		if r.Body != nil {
			requestBody, _ = io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// Create response writer wrapper
		rw := newResponseWriter(w)

		// Call next handler
		next(rw, r)

		// Calculate duration
		duration := time.Since(startTime).Milliseconds()

		// Parse request payload
		var payload map[string]interface{}
		if len(requestBody) > 0 {
			json.Unmarshal(requestBody, &payload)
		}

		// Parse response
		var response map[string]interface{}
		if rw.body.Len() > 0 {
			json.Unmarshal(rw.body.Bytes(), &response)
		}

		// Determine action and resource
		action := determineAction(r.Method, r.URL.Path)
		resource := determineResource(r.URL.Path)
		status := determineStatus(rw.statusCode)
		errorMsg := ""

		// Extract error message from response if status is error
		if status == "error" && response != nil {
			if msg, ok := response["error"].(string); ok {
				errorMsg = msg
			}
		}

		// Get client IP address
		ipAddress := getClientIP(r)

		// Get user agent
		userAgent := r.UserAgent()

		// Create activity log
		log := models.ActivityLog{
			TransactionID: transactionID,
			Action:        action,
			Resource:      resource,
			Method:        r.Method,
			Path:          r.URL.Path,
			Status:        status,
			StatusCode:    rw.statusCode,
			Payload:       payload,
			Response:      response,
			Error:         errorMsg,
			Duration:      duration,
			IPAddress:     ipAddress,
			UserAgent:     userAgent,
		}

		models.CreateActivityLog(log)

		// Log to console for real-time monitoring
		logToConsole(log)
	}
}

// getClientIP extracts the real client IP address
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

// logToConsole prints formatted log to console
func logToConsole(log models.ActivityLog) {
	statusIcon := "✅"
	if log.Status == "error" {
		statusIcon = "❌"
	}

	fmt.Printf("[%s] %s %s %s %s - %d (%dms) [TxID: %s]\n",
		log.Timestamp.Format("2006-01-02 15:04:05"),
		statusIcon,
		log.Method,
		log.Path,
		log.Action,
		log.StatusCode,
		log.Duration,
		log.TransactionID[:8], // Show first 8 chars of transaction ID
	)

	if log.Error != "" {
		fmt.Printf("  └─ Error: %s\n", log.Error)
	}
}

// determineAction determines the action type based on method and path
func determineAction(method, path string) string {
	switch method {
	case "GET":
		return "READ"
	case "POST":
		return "CREATE"
	case "PUT":
		return "UPDATE"
	case "DELETE":
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}

// determineResource extracts the resource name from the path
func determineResource(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/api/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}

// determineStatus determines if the request was successful or failed
func determineStatus(statusCode int) string {
	if statusCode >= 200 && statusCode < 300 {
		return "success"
	}
	return "error"
}
