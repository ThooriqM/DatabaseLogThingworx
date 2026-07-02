package logs

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"sort" // Change in here: Added sort package
	"strconv"
	"strings"
)

// LogEntry represents a single structured log line
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Origin    string `json:"origin"`
	Info      string `json:"info"`
	User      string `json:"user"`
	Session   string `json:"session"`
	Project   string `json:"project"`
	Thread    string `json:"thread"`
	Message   string `json:"message"`
}

// LogResponse represents the JSON structure returned by the API
type LogResponse struct {
	Logs []LogEntry `json:"logs"`
}

var logRegex = regexp.MustCompile(`^(\S+ \S+) \[L: ([^\]]+)\] \[O: ([^\]]+)\] \[I: ([^\]]*)\] \[U: ([^\]]*)\] \[S: ([^\]]*)\] \[P: ([^\]]*)\] \[T: ([^\]]+)\] (.*)$`)

func GetDBLogs(w http.ResponseWriter, r *http.Request) {
	limit := 100 // default limit
	filePath := "C:\\ThingWorxFoundation\\ThingworxStorage\\logs\\DatabaseLog.log"

	// Parse JSON Payload
	var payload struct {
		Limit int `json:"limit"`
	}

	if r.Body != nil {
		err := json.NewDecoder(r.Body).Decode(&payload)

		if err != nil {
			http.Error(w, "Failed to parse JSON payload: "+err.Error(), http.StatusBadRequest)
			return
		}

		if payload.Limit > 0 {
			limit = payload.Limit
		}
	}

	// Fallback if JSON payload is not provided, but URL parameter is provided
	if limit == 100 {
		limitStr := r.URL.Query().Get("limit")
		if limitStr != "" {
			if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
				limit = parsedLimit
			}
		}
	}

	// Read log file
	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, "Failed to read log file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	lines := strings.Split(string(data), "\n")

	var parsedLogs []LogEntry
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		matches := logRegex.FindStringSubmatch(line)
		if len(matches) == 10 {
			parsedLogs = append(parsedLogs, LogEntry{
				Timestamp: matches[1],
				Level:     matches[2],
				Origin:    matches[3],
				Info:      matches[4],
				User:      matches[5],
				Session:   matches[6],
				Project:   matches[7],
				Thread:    matches[8],
				Message:   matches[9],
			})
		} else {
			parsedLogs = append(parsedLogs, LogEntry{
				Message: line,
			})
		}
	}

	// Change in here: Extract username from path (e.g., /logs/Administrator)
	username := strings.TrimPrefix(r.URL.Path, "/logs/")

	// Change in here: Get sort parameter, default to "false" (descending)
	sortParam := r.URL.Query().Get("sort")
	if sortParam == "" {
		sortParam = "false"
	}
	isAscending := sortParam == "true"

	// Change in here: Filter by username if provided
	var filteredLogs []LogEntry
	for _, entry := range parsedLogs {
		if username == "" || strings.EqualFold(entry.User, username) {
			filteredLogs = append(filteredLogs, entry)
		}
	}

	// Change in here: Limit the number of rows returned
	if limit > len(filteredLogs) {
		limit = len(filteredLogs)
	}
	filteredLogs = filteredLogs[len(filteredLogs)-limit:]

	// Change in here: Sort the filtered logs by timestamp
	sort.Slice(filteredLogs, func(i, j int) bool {
		if isAscending {
			return filteredLogs[i].Timestamp < filteredLogs[j].Timestamp
		}
		return filteredLogs[i].Timestamp > filteredLogs[j].Timestamp
	})

	response := LogResponse{Logs: filteredLogs}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
