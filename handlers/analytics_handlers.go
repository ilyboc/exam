package handlers

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"sort"
	"time"

	"ilyboc/exam/logger"
)

type AnalyticsHandler struct {
	logger *logger.Logger
}

type AccessLog struct {
	Timestamp time.Time `json:"timestamp"`
	Path      string    `json:"path"`
	Method    string    `json:"method"`
	UserAgent string    `json:"userAgent"`
	IP        string    `json:"ip"`
}

type ChartDataPoint struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type AnalyticsResponse struct {
	Logs      []AccessLog      `json:"logs"`
	ChartData []ChartDataPoint `json:"chartData"`
	TotalLogs int              `json:"totalLogs"`
}

func NewAnalyticsHandler(log *logger.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		logger: log,
	}
}

func (h *AnalyticsHandler) parseAccessLog(line string) (*AccessLog, error) {
	// Parse nginx access log format
	// Example: 172.31.30.163 - - [21/Oct/2025:21:53:35 +0900] "GET /components/ProductsPage.js HTTP/1.1" 200 3512 "..." "Mozilla/5.0..." "..." rt=0.000

	// Regex pattern for nginx log
	pattern := `^(\S+) - - \[([^\]]+)\] "(\S+) (\S+) [^"]+" (\d+) \d+ "[^"]*" "([^"]+)"`
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(line)

	if len(matches) < 7 {
		return nil, nil // Skip malformed lines
	}

	// Parse timestamp: [21/Oct/2025:21:53:35 +0900]
	timestampStr := matches[2]
	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", timestampStr)
	if err != nil {
		return nil, err
	}

	return &AccessLog{
		Timestamp: timestamp,
		IP:        matches[1],
		Method:    matches[3],
		Path:      matches[4],
		UserAgent: matches[6],
	}, nil
}

func (h *AnalyticsHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	logFilePath := "/var/log/nginx/ilyes.exam.bonp.me.access.log"

	// Check if file exists
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		h.logger.Error("Access log file not found", err)
		http.Error(w, "Access log file not found", http.StatusNotFound)
		return
	}

	file, err := os.Open(logFilePath)
	if err != nil {
		h.logger.Error("Failed to open access log", err)
		http.Error(w, "Failed to open access log", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	var logs []AccessLog
	scanner := bufio.NewScanner(file)

	// Read all lines
	for scanner.Scan() {
		line := scanner.Text()
		if log, err := h.parseAccessLog(line); err == nil && log != nil {
			logs = append(logs, *log)
		}
	}

	if err := scanner.Err(); err != nil {
		h.logger.Error("Failed to read access log", err)
		http.Error(w, "Failed to read access log", http.StatusInternalServerError)
		return
	}

	// Sort logs by timestamp descending (newest first)
	sort.Slice(logs, func(i, j int) bool {
		return logs[i].Timestamp.After(logs[j].Timestamp)
	})

	// Get last 100 logs
	displayLogs := logs
	if len(logs) > 100 {
		displayLogs = logs[:100]
	}

	// Generate chart data for last 60 minutes
	chartData := h.generateChartData(logs)

	response := AnalyticsResponse{
		Logs:      displayLogs,
		ChartData: chartData,
		TotalLogs: len(logs),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Successfully served analytics data")
}

func (h *AnalyticsHandler) generateChartData(logs []AccessLog) []ChartDataPoint {
	now := time.Now()
	minuteCounts := make(map[string]int)

	// Initialize last 60 minutes with 0
	for i := 59; i >= 0; i-- {
		minuteTime := now.Add(time.Duration(-i) * time.Minute)
		key := minuteTime.Format("15:04")
		minuteCounts[key] = 0
	}

	// Count logs per minute for the last hour
	for _, log := range logs {
		minutesAgo := int(now.Sub(log.Timestamp).Minutes())
		if minutesAgo < 60 && minutesAgo >= 0 {
			key := log.Timestamp.Format("15:04")
			minuteCounts[key]++
		}
	}

	// Convert map to sorted slice
	var chartData []ChartDataPoint

	// Create sorted list of time keys
	var keys []string
	for k := range minuteCounts {
		keys = append(keys, k)
	}

	// Sort keys chronologically
	sort.Slice(keys, func(i, j int) bool {
		timeI, _ := time.Parse("15:04", keys[i])
		timeJ, _ := time.Parse("15:04", keys[j])
		return timeI.Before(timeJ)
	})

	// Build chart data in sorted order
	for _, key := range keys {
		chartData = append(chartData, ChartDataPoint{
			Label: key,
			Value: minuteCounts[key],
		})
	}

	return chartData
}

func (h *AnalyticsHandler) writeJSONResponse(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return err
	}
	return nil
}
