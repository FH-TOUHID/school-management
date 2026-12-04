package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/school"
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
	secureCookie := strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true")
	store, err := storage.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	for _, name := range []string{"users", "sessions", "academic_years", "classes", "sections", "subjects",
		"class_subjects", "students", "enrollments", "teachers", "teacher_assignments",
		school.Collection, school.OperationsCollection, school.AssessmentCollection, "attendance", "routines", "exams", "marks", "notices", "demo_notes"} {
		if err := store.EnsureCollection(name); err != nil {
			log.Fatal(err)
		}
	}
	service, err := auth.NewService(store)
	if err != nil {
		log.Fatal(err)
	}
	httpAuth := auth.NewHTTP(service, secureCookie)
	mux := http.NewServeMux()
	schoolHTTP := school.HTTP{Store: store, Auth: service, Mutex: &sync.Mutex{}}
	mux.HandleFunc("GET /api/school", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.Get))
	mux.HandleFunc("PUT /api/school", httpAuth.RequireRoles("admin")(schoolHTTP.Put))
	mux.HandleFunc("GET /api/operations", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.GetOperations))
	mux.HandleFunc("PUT /api/operations/attendance", httpAuth.RequireRoles("admin", "teacher")(schoolHTTP.SaveAttendance))
	mux.HandleFunc("PUT /api/operations/routine", httpAuth.RequireRoles("admin")(schoolHTTP.SaveRoutine))
	mux.HandleFunc("DELETE /api/operations/routine", httpAuth.RequireRoles("admin")(schoolHTTP.DeleteRoutine))
	mux.HandleFunc("GET /api/assessments", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.GetAssessment))
	mux.HandleFunc("POST /api/assessments", httpAuth.RequireRoles("admin", "teacher")(schoolHTTP.SaveAssessment))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"status": "success", "message": "Go backend connected!", "storage": "json files ready", "auth": "ready"})
	})
	mux.HandleFunc("GET /api/demo-notes", func(w http.ResponseWriter, r *http.Request) {
		var notes []DemoNote
		if err := store.Read("demo_notes", &notes); err != nil {
			http.Error(w, "Read failed", 500)
			return
		}
		respond(w, 200, notes)
	})
	mux.HandleFunc("POST /api/auth/login", httpAuth.Login)
	mux.HandleFunc("GET /api/auth/me", httpAuth.Me)
	mux.HandleFunc("POST /api/auth/logout", httpAuth.Logout)
	mux.HandleFunc("POST /api/auth/change-password", httpAuth.ChangePassword)
	mux.HandleFunc("GET /api/admin/users", httpAuth.RequireRoles("admin")(httpAuth.ListAccounts))
	mux.HandleFunc("POST /api/admin/users", httpAuth.RequireRoles("admin")(httpAuth.CreateAccount))
	mux.HandleFunc("GET /api/admin/ping", httpAuth.RequireRoles("admin")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "admin"}) }))
	mux.HandleFunc("GET /api/teacher/ping", httpAuth.RequireRoles("teacher")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "teacher"}) }))
	mux.HandleFunc("GET /api/student/ping", httpAuth.RequireRoles("student")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "student"}) }))

	srv := &http.Server{Addr: addr, Handler: corsMiddleware(mux, allowedOrigin), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Backend listening on http://%s with JSON storage %s", addr, dataDir)
	if !secureCookie {
		log.Println("Cookies are HTTP-only but not Secure: development only. Set COOKIE_SECURE=true behind HTTPS in deployment.")
	}
	log.Fatal(srv.ListenAndServe())
}
func envOr(key, def string) string {
	if x := os.Getenv(key); x != "" {
		return x
	}
	return def
}
func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func corsMiddleware(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Requested-With")
		}
		if r.Method == http.MethodOptions {
			if origin != allowedOrigin {
				http.Error(w, "Origin not allowed", 403)
				return
			}
			w.WriteHeader(204)
			return
		}
		// SameSite + a custom header and Origin checking protect cookie-based JSON writes.
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin != "" && origin != allowedOrigin {
				http.Error(w, "Origin not allowed", 403)
				return
			}
			if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
				http.Error(w, "Missing X-Requested-With header", 403)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
