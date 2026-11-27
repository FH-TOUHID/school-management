package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/school-management/backend/internal/storage"
)

type DemoNote struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

func main() {
	dataDir := envOr("DATA_DIR", "data")
	addr := envOr("ADDR", "localhost:8080")
	allowedOrigin := envOr("CORS_ORIGIN", "http://localhost:5173")

	store, err := storage.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	// Real collections start as empty [] and remain unchanged on restarts.
	for _, name := range []string{
		"users", "academic_years", "classes", "sections", "subjects",
		"class_subjects", "students", "enrollments", "teachers",
		"teacher_assignments", "attendance", "routines", "exams",
		"marks", "notices", "demo_notes",
	} {
		if err := store.EnsureCollection(name); err != nil {
			log.Fatal(err)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{
			"status":  "success",
			"message": "Go backend connected!",
			"storage": "json files ready",
		})
	})
	// Temporary demo-only READ endpoint. No real student data exposed here.
	mux.HandleFunc("/api/demo-notes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var notes []DemoNote
		if err := store.Read("demo_notes", &notes); err != nil {
			log.Printf("read demo notes: %v", err)
			http.Error(w, "Could not read demo notes", http.StatusInternalServerError)
			return
		}
		respondJSON(w, http.StatusOK, notes)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           corsMiddleware(mux, allowedOrigin),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Go backend running at http://%s", addr)
	log.Printf("JSON data directory: %s", dataDir)
	log.Fatal(srv.ListenAndServe())
}

func respondJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("JSON response: %v", err)
	}
}

func corsMiddleware(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		if r.Method == http.MethodOptions {
			if origin != allowedOrigin {
				http.Error(w, "Origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
