package main

import (
	"encoding/hex"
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

func main() {
	dataDir := envOr("DATA_DIR", "data")
	addr := envOr("ADDR", "localhost:8080")
	allowedOrigin := envOr("CORS_ORIGIN", "http://localhost:5173")
	secureCookie := strings.EqualFold(os.Getenv("COOKIE_SECURE"), "true")
	realKey, demoKey := os.Getenv("SMS_SETUP_KEY"), os.Getenv("SMS_DEMO_SETUP_KEY")
	_ = os.Unsetenv("SMS_SETUP_KEY")
	_ = os.Unsetenv("SMS_DEMO_SETUP_KEY")
	real, err := newWorkspace(dataDir, realKey, secureCookie, false)
	if err != nil {
		log.Fatal(err)
	}
	var demo *http.ServeMux
	var demoDir string
	if strings.EqualFold(os.Getenv("SMS_DEMO_MODE"), "true") {
		if len(demoKey) != 64 || demoKey == realKey || demoKey != strings.ToLower(demoKey) {
			log.Fatal("SMS_DEMO_SETUP_KEY must be a separate 64-character lowercase hex key")
		}
		if _, err := hex.DecodeString(demoKey); err != nil {
			log.Fatal("Invalid SMS_DEMO_SETUP_KEY")
		}
		demoDir, err = os.MkdirTemp("", "sms-demo-workspace-")
		if err != nil {
			log.Fatal(err)
		}
		demo, err = newWorkspace(demoDir, demoKey, secureCookie, true)
		if err != nil {
			_ = os.RemoveAll(demoDir)
			log.Fatal(err)
		}
		// ListenAndServe returns only on shutdown/error; demo data is intentionally ephemeral.
		defer os.RemoveAll(demoDir)
	}
	srv := &http.Server{Addr: addr, Handler: corsMiddleware(workspaceRoutes(real, demo), allowedOrigin), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Backend listening on http://%s with JSON storage %s", addr, dataDir)
	if !secureCookie {
		log.Println("Cookies are HTTP-only but not Secure: development only. Set COOKIE_SECURE=true behind HTTPS in deployment.")
	}
	if err := srv.ListenAndServe(); err != nil {
		if demoDir != "" {
			_ = os.RemoveAll(demoDir)
		}
		log.Fatal(err)
	}
}
func newWorkspace(dataDir, setupKey string, secureCookie, demo bool) (*http.ServeMux, error) {
	store, err := storage.New(dataDir)
	if err != nil {
		return nil, err
	}
	collections := []string{"users", "sessions", "academic_years", "classes", "sections", "subjects",
		"class_subjects", "students", "enrollments", "teachers", "teacher_assignments",
		school.Collection, school.OperationsCollection, school.AssessmentCollection, "attendance", "routines", "exams", "marks", "notices", "demo_notes"}
	for _, name := range collections {
		if err := store.EnsureCollection(name); err != nil {
			return nil, err
		}
	}
	if demo {
		seeded, err := school.SeedDemo(store, collections)
		if err != nil {
			return nil, err
		}
		if seeded {
			log.Println("Initialized fictional demo records; authority setup remains required.")
		} else {
			log.Println("Demo initialization skipped: existing data preserved.")
		}
	}
	service, err := auth.NewService(store)
	if err != nil {
		return nil, err
	}
	httpAuth := auth.NewHTTP(service, secureCookie)
	httpAuth.AuthoritySetupKey = setupKey
	if demo {
		httpAuth.SessionCookieName = "edusphere_demo_session"
	}
	mux := http.NewServeMux()
	schoolHTTP := school.HTTP{Store: store, Auth: service, Mutex: &sync.Mutex{}, SessionCookieName: httpAuth.SessionCookieName}
	httpAuth.RegisterAuthorityRoutes(mux, schoolHTTP.Mutex)
	mux.HandleFunc("GET /api/school", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.Get))
	mux.HandleFunc("PUT /api/school", httpAuth.RequireRoles("admin")(schoolHTTP.Put))
	mux.HandleFunc("GET /api/operations", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.GetOperations))
	mux.HandleFunc("PUT /api/operations/attendance", httpAuth.RequireRoles("teacher")(schoolHTTP.SaveAttendance))
	mux.HandleFunc("PUT /api/operations/routine", httpAuth.RequireRoles("admin")(schoolHTTP.SaveRoutine))
	mux.HandleFunc("DELETE /api/operations/routine", httpAuth.RequireRoles("admin")(schoolHTTP.DeleteRoutine))
	mux.HandleFunc("GET /api/assessments", httpAuth.RequireRoles("admin", "teacher", "student")(schoolHTTP.GetAssessment))
	mux.HandleFunc("POST /api/assessments", httpAuth.RequireRoles("admin", "teacher")(schoolHTTP.SaveAssessment))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"status": "success", "message": "Go backend connected!", "storage": "json files ready", "auth": "ready"})
	})
	mux.HandleFunc("POST /api/auth/login", httpAuth.Login)
	mux.HandleFunc("GET /api/auth/me", httpAuth.Me)
	mux.HandleFunc("POST /api/auth/logout", httpAuth.Logout)
	mux.HandleFunc("POST /api/auth/change-password", httpAuth.ChangePassword)
	mux.HandleFunc("GET /api/admin/users", httpAuth.RequireRoles("admin")(httpAuth.ListAccounts))
	mux.HandleFunc("POST /api/admin/users", httpAuth.RequireRoles("admin")(httpAuth.CreateAccount))
	mux.HandleFunc("POST /api/admin/users/reset-password", httpAuth.RequireRoles("admin")(httpAuth.ResetAccountPassword))
	mux.HandleFunc("DELETE /api/admin/users/{id}", httpAuth.RequireRoles("admin")(schoolHTTP.DeleteLoginAccount))
	mux.HandleFunc("GET /api/admin/ping", httpAuth.RequireRoles("admin")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "admin"}) }))
	mux.HandleFunc("GET /api/teacher/ping", httpAuth.RequireRoles("teacher")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "teacher"}) }))
	mux.HandleFunc("GET /api/student/ping", httpAuth.RequireRoles("student")(func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"role": "student"}) }))

	return mux, nil
}

func workspaceRoutes(real, demo *http.ServeMux) *http.ServeMux {
	root := http.NewServeMux()
	root.HandleFunc("GET /api/demo/status", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]bool{"enabled": demo != nil}) })
	if demo != nil {
		root.Handle("/api/demo/", http.StripPrefix("/api/demo", demo))
	} else {
		root.HandleFunc("/api/demo/", func(w http.ResponseWriter, r *http.Request) {
			respond(w, 404, map[string]string{"error": "Demo workspace is disabled"})
		})
	}
	root.Handle("/", real)
	return root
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
