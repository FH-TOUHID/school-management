package auth

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/school-management/backend/internal/storage"
)

func testService(t *testing.T) (*Service, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	return service, dir
}
func TestPasswordAndRoleFlow(t *testing.T) {
	service, dir := testService(t)
	admin, err := service.CreateInitialAdmin("Admin", "admin@school.test", "StrongAdminPass!123")
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != "admin" || admin.MustChangePassword {
		t.Fatalf("bad admin user: %+v", admin)
	}
	if _, err := service.CreateInitialAdmin("Second", "second@school.test", "StrongAdminPass!123"); err == nil {
		t.Fatal("second admin should be refused")
	}
	teacher, err := service.CreateStaffOrStudent("Teacher", "TCH001", "teacher", "TeacherTemp!234")
	if err != nil {
		t.Fatal(err)
	}
	if !teacher.MustChangePassword {
		t.Fatal("temporary teacher password should be flagged")
	}
	if _, err := service.CreateStaffOrStudent("Again", "tch001", "teacher", "TeacherTemp!234"); err == nil {
		t.Fatal("duplicate login ID")
	}
	if _, err := service.CreateStaffOrStudent("Attacker", "new-admin", "admin", "StrongAdminPass!123"); err == nil {
		t.Fatal("admin role should not be creatable")
	}
	if _, _, err := service.Login("tch001", "wrong-password", SessionTTL); err == nil {
		t.Fatal("wrong password accepted")
	}
	profile, session, err := service.Login("tch001", "TeacherTemp!234", SessionTTL)
	if err != nil || profile.ID != teacher.ID || len(session) != 64 {
		t.Fatalf("login failed: %v", err)
	}
	user, err := service.AuthenticateSession(session)
	if err != nil || user.Role != "teacher" {
		t.Fatalf("session failed: %v", err)
	}
	// No plaintext session tokens or passwords may exist on disk.
	sessionBytes, err := os.ReadFile(filepath.Join(dir, "sessions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sessionBytes, []byte(session)) {
		t.Fatal("raw token leaked to session JSON")
	}
	usersBytes, err := os.ReadFile(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(usersBytes, []byte("TeacherTemp!234")) {
		t.Fatal("password leaked to user JSON")
	}
	if err := service.ChangePassword(user, "TeacherTemp!234", "UpdatedTeacherPass!567"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AuthenticateSession(session); err == nil {
		t.Fatal("old session remains valid after password change")
	}
	if _, _, err := service.Login("tch001", "TeacherTemp!234", SessionTTL); err == nil {
		t.Fatal("old password remains valid")
	}
	_, newSession, err := service.Login("tch001", "UpdatedTeacherPass!567", SessionTTL)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RevokeSession(newSession); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AuthenticateSession(newSession); err == nil {
		t.Fatal("revoked token is valid")
	}
	// Reopening store proves persisted sessions/users can be read across restarts.
	reopenedStore, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := NewService(reopenedStore)
	if err != nil {
		t.Fatal(err)
	}
	users, err := reopened.ListUsers()
	if err != nil || len(users) != 2 {
		t.Fatalf("persisted users missing: %v", err)
	}
}

func TestHTTPLoginCookieAndPermissions(t *testing.T) {
	service, _ := testService(t)
	_, err := service.CreateInitialAdmin("Admin", "admin@school.test", "StrongAdminPass!123")
	if err != nil {
		t.Fatal(err)
	}
	endpoints := NewHTTP(service, false)
	loginBody, _ := json.Marshal(map[string]string{"loginId": "admin@school.test", "password": "StrongAdminPass!123"})
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/auth/login", bytes.NewReader(loginBody))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	endpoints.Login(response, request)
	if response.Code != 200 {
		t.Fatalf("login expected 200, got %d %s", response.Code, response.Body.String())
	}
	cookie := response.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie properties wrong: %+v", cookie)
	}
	adminRoute := endpoints.RequireRoles("admin")(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"ok": "yes"}) })
	protectedRequest := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/admin/ping", nil)
	protectedRequest.AddCookie(cookie)
	protectedResponse := httptest.NewRecorder()
	adminRoute(protectedResponse, protectedRequest)
	if protectedResponse.Code != 200 {
		t.Fatal("admin route rejected")
	}
	teacherRoute := endpoints.RequireRoles("teacher")(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"ok": "yes"}) })
	forbidden := httptest.NewRecorder()
	teacherRoute(forbidden, protectedRequest)
	if forbidden.Code != 403 {
		t.Fatalf("admin wrongly accessed teacher-only route: %d", forbidden.Code)
	}
	logoutRequest := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/auth/logout", strings.NewReader("{}"))
	logoutRequest.AddCookie(cookie)
	logoutResponse := httptest.NewRecorder()
	endpoints.Logout(logoutResponse, logoutRequest)
	if logoutResponse.Code != 200 {
		t.Fatal("logout failed")
	}
	if _, err := service.AuthenticateSession(cookie.Value); err == nil {
		t.Fatal("logout did not revoke session")
	}
}

func TestExpiredSession(t *testing.T) {
	s, _ := testService(t)
	_, err := s.CreateInitialAdmin("Admin", "admin@school.test", "StrongAdminPass!123")
	if err != nil {
		t.Fatal(err)
	}
	user, err := s.authenticate("admin@school.test", "StrongAdminPass!123")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := s.CreateSession(user, -time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(tok); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestPBKDF2SHA256PublishedVector(t *testing.T) {
	got := pbkdf2SHA256([]byte("password"), []byte("salt"), 1, 32)
	want := "120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b"
	if hex.EncodeToString(got) != want {
		t.Fatalf("PBKDF2 known-answer test failed: %x", got)
	}
}
