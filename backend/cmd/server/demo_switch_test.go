package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
)

func TestDemoWorkspaceIsolation(t *testing.T) {
	realDir, demoDir := t.TempDir(), t.TempDir()
	realKey, demoKey := strings.Repeat("a", 64), strings.Repeat("b", 64)
	real, err := newWorkspace(realDir, realKey, false, false)
	if err != nil {
		t.Fatal(err)
	}
	demo, err := newWorkspace(demoDir, demoKey, false, true)
	if err != nil {
		t.Fatal(err)
	}
	root := workspaceRoutes(real, demo)
	call := func(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Requested-With", "XMLHttpRequest")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		root.ServeHTTP(w, r)
		return w
	}
	setup := func(key string) string {
		b, _ := json.Marshal(auth.AuthorityInput{Action: "setup", Key: key, NextKey: strings.Repeat("c", 64), Name: "School Owner", LoginID: "owner", Password: "Owner-password-123", ConfirmPassword: "Owner-password-123", SchoolName: "Test school", Designation: "Chairman"})
		return string(b)
	}
	// A normal installation's secret must not initialize demo authority.
	if w := call("POST", "/api/demo/api/authority/setup", setup(realKey)); w.Code != 403 {
		t.Fatalf("real setup key accepted in demo: %d %s", w.Code, w.Body)
	}
	// Pre-existing legacy admins are valid in both stores, independently.
	for _, dir := range []string{realDir, demoDir} {
		st, e := storage.New(dir)
		if e != nil {
			t.Fatal(e)
		}
		s, e := auth.NewService(st)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.CreateInitialAdmin("Admin", "admin", "Demo-password-123"); e != nil {
			t.Fatal(e)
		}
	}
	login := func(prefix string) *http.Cookie {
		w := call("POST", prefix+"/api/auth/login", `{"loginId":"admin","password":"Demo-password-123"}`)
		if w.Code != 200 {
			t.Fatalf("login: %d %s", w.Code, w.Body)
		}
		return w.Result().Cookies()[0]
	}
	rc, dc := login(""), login("/api/demo")
	if rc.Name == dc.Name {
		t.Fatal("session cookie names overlap")
	}
	if w := call("GET", "/api/school", "", dc); w.Code != 401 {
		t.Fatalf("demo cookie accepted in real: %d", w.Code)
	}
	if w := call("GET", "/api/demo/api/school", "", rc); w.Code != 401 {
		t.Fatalf("real cookie accepted in demo: %d", w.Code)
	}
	for _, x := range []struct {
		path  string
		count int
	}{{"/api/school", 0}, {"/api/demo/api/school", 24}} {
		w := call("GET", x.path, "", rc, dc)
		var data struct {
			Students []json.RawMessage `json:"students"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Students) != x.count {
			t.Fatalf("%s: %d students=%d body=%s", x.path, w.Code, len(data.Students), w.Body)
		}
	}
	before, e := os.ReadFile(filepath.Join(realDir, "sessions.json"))
	if e != nil {
		t.Fatal(e)
	}
	w := call("POST", "/api/demo/api/auth/logout", "{}", rc, dc)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	after, e := os.ReadFile(filepath.Join(realDir, "sessions.json"))
	if e != nil || string(before) != string(after) {
		t.Fatal("demo logout changed real sessions")
	}
	if w = call("GET", "/api/auth/me", "", rc, dc); w.Code != 200 {
		t.Fatal("real session lost")
	}
	if w = call("GET", "/api/demo/api/auth/me", "", rc, dc); w.Code != 401 {
		t.Fatal("demo session survived logout")
	}
}

func TestDisabledDemoNeverFallsThrough(t *testing.T) {
	real, err := newWorkspace(t.TempDir(), "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	h := workspaceRoutes(real, nil)
	for _, p := range []string{"/api/demo/api/health", "/api/demo/api/school"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 404 {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/demo/status", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"enabled":false`) {
		t.Fatal(w.Body.String())
	}
}
