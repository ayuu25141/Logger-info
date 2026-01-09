package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

/* ---------- Log Structure ---------- */
type LogEntry struct {
	Timestamp   time.Time `json:"timestamp"`
	RequestID   string    `json:"request_id"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	Query       string    `json:"query"`
	Protocol    string    `json:"protocol"`
	IP          string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
	Referer     string    `json:"referer"`
	Language    string    `json:"language"`
	ContentType string    `json:"content_type"`
	ContentLen  int64     `json:"content_length"`
	Cookies     int       `json:"cookies_count"`
	TLS         bool      `json:"tls"`
	Latency     int64     `json:"latency_ms"`
	Encoding string  `json:"accept-Encoding"`
}

/* ---------- Main ---------- */
func main() {
	mux := http.NewServeMux()

	handler := http.HandlerFunc(getInfoHandler)

	// APPLY middleware
	mux.Handle("/getinfo", LoggerMiddleware(handler))

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}

/* ---------- Handler ---------- */
func getInfoHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Logging info created successfully")
}

/* ---------- Middleware ---------- */
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		entry := LogEntry{
			Timestamp:   time.Now(),
	Method:      r.Method,
	Path:        r.URL.Path,
	IP:          r.RemoteAddr, // later we can clean it
	Latency:     time.Since(start).Milliseconds(),
	Protocol:    r.Proto,
	UserAgent:   r.Header.Get("User-Agent"),
	Referer:     r.Referer(),
	Language:    r.Header.Get("Accept-Language"),
	Encoding:    r.Header.Get("Accept-Encoding"),
	ContentType: r.Header.Get("Content-Type"),
	ContentLen:  r.ContentLength,	
		}

		WriteLog(entry)
	})
}

/* ---------- File Logger ---------- */
func WriteLog(entry LogEntry) {
	file, err := os.OpenFile("access.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("File error:", err)
		return
	}
	defer file.Close()

	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Println("JSON error:", err)
		return
	}

	file.Write(append(data, '\n'))
}
