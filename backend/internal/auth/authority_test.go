package auth

import (
	"encoding/json"
	"errors"
	"example.com/school-management/backend/internal/storage"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func authorityTestService(t *testing.T) *Service {
	t.Helper()
	st, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(st)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func authorityTestKey(c string) string { return strings.Repeat(c, 64) }
func authorityTestSetup(t *testing.T, s *Service) User {
	t.Helper()
	p := AuthorityInput{Action: "setup", Key: authorityTestKey("a"), NextKey: authorityTestKey("b"), Name: "Chairman", LoginID: "authority01", Password: "Chairman-password-123", ConfirmPassword: "Chairman-password-123", SchoolName: "School", Designation: "Chairman"}
	if err := s.ChangeAuthority(User{}, authorityTestKey("a"), p); err != nil {
		t.Fatal(err)
	}
	users, err := s.allUsers()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if u.Role == AuthorityRole {
			return u
		}
	}
	t.Fatal("authority missing")
	return User{}
}
func TestAuthorityLifecycle(t *testing.T) {
	s := authorityTestService(t)
	old, err := s.CreateInitialAdmin("Existing head", "admin01", "Original-password-123")
	if err != nil {
		t.Fatal(err)
	}
	staff, err := s.CreateStaffOrStudent("Teacher", "teacher01", "teacher", "Teacher-password-123")
	if err != nil {
		t.Fatal(err)
	}
	p := AuthorityInput{Action: "setup", Key: authorityTestKey("c"), NextKey: authorityTestKey("b"), Name: "Chairman", LoginID: "authority01", Password: "Chairman-password-123", ConfirmPassword: "Chairman-password-123", SchoolName: "School", Designation: "Chairman"}
	if err = s.ChangeAuthority(User{}, authorityTestKey("a"), p); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("wrong setup key: %v", err)
	}
	sa := authorityTestSetup(t, s)
	p.Key = authorityTestKey("a")
	if err = s.ChangeAuthority(User{}, authorityTestKey("a"), p); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("setup replay: %v", err)
	}
	view, err := s.AuthorityOverview(sa)
	if err != nil || view.Admin == nil || view.Admin.ID != old.ID {
		t.Fatalf("existing admin not preserved: %+v %v", view, err)
	}
	_, oldToken, err := s.Login("admin01", "Original-password-123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	oldUser, err := s.getByID(old.ID)
	if err != nil {
		t.Fatal(err)
	}
	p = AuthorityInput{Action: "replace-admin", CurrentPassword: "Chairman-password-123", TargetID: old.ID, Name: "New Head", LoginID: "admin02", Password: "New-head-password-123", ConfirmPassword: "New-head-password-123"}
	if err = s.ChangeAuthority(oldUser, "", p); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("admin escalated: %v", err)
	}
	bad := p
	bad.CurrentPassword = "bad"
	if err = s.ChangeAuthority(sa, "", bad); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("wrong password: %v", err)
	}
	if err = s.ChangeAuthority(sa, "", p); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(oldToken); err == nil {
		t.Fatal("old admin session survived")
	}
	view, err = s.AuthorityOverview(sa)
	if err != nil || view.Admin == nil || view.Admin.ID == old.ID || !view.Admin.MustChangePassword {
		t.Fatalf("bad replacement: %+v %v", view, err)
	}
	if _, err = s.getByID(staff.ID); err != nil {
		t.Fatal("staff lost")
	}
	if _, err = s.ReplaceAdmin(view.Admin.ID, "Bypass", "bypass", "Bypass-password-123"); err == nil {
		t.Fatal("legacy replace bypass")
	}
	if err = s.ResetAdminPassword(view.Admin.ID, "Bypass-password-123"); err == nil {
		t.Fatal("legacy reset bypass")
	}
	if _, err = s.CreateInitialAdmin("Bypass", "bypass", "Bypass-password-123"); err == nil {
		t.Fatal("legacy create bypass")
	}
	_, saToken, err := s.Login(sa.LoginID, "Chairman-password-123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	p = AuthorityInput{Action: "recover-reset", Key: authorityTestKey("b"), NextKey: authorityTestKey("c"), Password: "New-chair-password-123", ConfirmPassword: "New-chair-password-123"}
	if err = s.ChangeAuthority(User{}, "", p); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateSession(saToken); err == nil {
		t.Fatal("old authority session survived")
	}
	if err = s.ChangeAuthority(User{}, "", p); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("old recovery key replay: %v", err)
	}
	current, err := s.getByID(sa.ID)
	if err != nil || !VerifyPassword(current.PasswordHash, p.Password) {
		t.Fatal("reset changed identity or wrong password")
	}
	p = AuthorityInput{Action: "recover-replace", Key: authorityTestKey("c"), NextKey: authorityTestKey("d"), Name: "Next Chairman", LoginID: "authority02", Designation: "Chairman", Password: "Next-chair-password-123", ConfirmPassword: "Next-chair-password-123"}
	if err = s.ChangeAuthority(User{}, "", p); err != nil {
		t.Fatal(err)
	}
	if _, err = s.getByID(sa.ID); !errors.Is(err, ErrNoAccount) {
		t.Fatal("old authority remains")
	}
	users, err := s.allUsers()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if u.Role == AuthorityRole {
			if u.ID == sa.ID || len(u.AuthorityAudit) != 4 || u.SchoolName != "School" {
				t.Fatalf("history/identity invalid: %+v", u.Public())
			}
			if u.RecoveryHash == authorityTestKey("d") {
				t.Fatal("plaintext key stored")
			}
			return
		}
	}
	t.Fatal("no replacement authority")
}
func TestAuthorityFreshCreationAndRotation(t *testing.T) {
	s := authorityTestService(t)
	sa := authorityTestSetup(t, s)
	p := AuthorityInput{Action: "create-admin", Name: "Head", LoginID: "admin01", Password: "First-head-password-123", ConfirmPassword: "First-head-password-123", CurrentPassword: "Chairman-password-123"}
	if err := s.ChangeAuthority(sa, "", p); err != nil {
		t.Fatal(err)
	}
	if err := s.ChangeAuthority(sa, "", p); !errors.Is(err, ErrAuthorityConflict) {
		t.Fatalf("duplicate admin: %v", err)
	}
	v, err := s.AuthorityOverview(sa)
	if err != nil || v.Admin == nil {
		t.Fatal("admin missing")
	}
	p = AuthorityInput{Action: "reset-admin", TargetID: v.Admin.ID, Password: "Second-head-password-123", ConfirmPassword: "Second-head-password-123", CurrentPassword: "Chairman-password-123"}
	if err = s.ChangeAuthority(sa, "", p); err != nil {
		t.Fatal(err)
	}
	v2, err := s.AuthorityOverview(sa)
	if err != nil || v2.Admin.ID != v.Admin.ID {
		t.Fatal("reset changed ID")
	}
	p = AuthorityInput{Action: "rotate-key", Key: authorityTestKey("b"), NextKey: authorityTestKey("e"), CurrentPassword: "Chairman-password-123"}
	if err = s.ChangeAuthority(sa, "", p); err != nil {
		t.Fatal(err)
	}
	if err = s.ChangeAuthority(sa, "", p); !errors.Is(err, ErrAuthorityDenied) {
		t.Fatalf("old key reused: %v", err)
	}
}
func TestAuthorityConcurrentSetup(t *testing.T) {
	s := authorityTestService(t)
	p := AuthorityInput{Action: "setup", Key: authorityTestKey("a"), NextKey: authorityTestKey("b"), Name: "Chairman", LoginID: "authority01", Password: "Chairman-password-123", ConfirmPassword: "Chairman-password-123", SchoolName: "School", Designation: "Chairman"}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results <- s.ChangeAuthority(User{}, authorityTestKey("a"), p) }()
	}
	wg.Wait()
	close(results)
	success := 0
	for e := range results {
		if e == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("%d successful setups", success)
	}
}
func TestAuthorityHTTPAccess(t *testing.T) {
	s := authorityTestService(t)
	sa := authorityTestSetup(t, s)
	admin, err := s.CreateStaffOrStudent("Teacher", "teacher01", "teacher", "Teacher-password-123")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.getByID(admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	a := NewHTTP(s, false)
	mux := http.NewServeMux()
	a.RegisterAuthorityRoutes(mux, &sync.Mutex{})
	mux.HandleFunc("GET /academic", a.RequireRoles("admin", "teacher", "student")(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Requested-With", "XMLHttpRequest")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := call("GET", "/api/authority/overview", "", ""); w.Code != 401 {
		t.Fatalf("guest overview %d", w.Code)
	}
	teacherToken, err := s.CreateSession(u, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if w := call("POST", "/api/authority/manage", teacherToken, `{}`); w.Code != 403 {
		t.Fatalf("teacher manage %d", w.Code)
	}
	token, err := s.CreateSession(sa, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if w := call("GET", "/academic", token, ""); w.Code != 403 {
		t.Fatalf("authority academic access %d", w.Code)
	}
	w := call("GET", "/api/authority/overview", token, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), sa.RecoveryHash) || strings.Contains(w.Body.String(), sa.PasswordHash) {
		t.Fatalf("overview failure or secret leak: %d", w.Code)
	}
	w = call("GET", "/api/authority/status", "", "")
	var state map[string]any
	if json.Unmarshal(w.Body.Bytes(), &state) != nil || state["initialized"] != true || state["setupAvailable"] != false {
		t.Fatalf("bad public status %s", w.Body.String())
	}
	for i := 0; i < 5; i++ {
		w = call("POST", "/api/authority/recover", "", `{"action":"recover-reset","key":"bad"}`)
		if w.Code != 403 {
			t.Fatalf("bad recovery %d", w.Code)
		}
	}
	if w = call("POST", "/api/authority/recover", "", `{}`); w.Code != 429 {
		t.Fatalf("recovery limit %d", w.Code)
	}
}
