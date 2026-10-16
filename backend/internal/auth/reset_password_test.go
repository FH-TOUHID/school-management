package auth

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/school-management/backend/internal/storage"
)

func resetFixture(t *testing.T) (*Service, string, User, PublicUser, string, string) {
	t.Helper()
	dir := t.TempDir()
	st, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(st)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateInitialAdmin("Admin", "admin", "AdminOriginal!123")
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.CreateStaffOrStudent("Student", "student01", "student", "StudentOriginal!123")
	if err != nil {
		t.Fatal(err)
	}
	_, at, err := s.Login(a.LoginID, "AdminOriginal!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, ut, err := s.Login(u.LoginID, "StudentOriginal!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	actor, err := s.AuthenticateSession(at)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir, actor, u, at, ut
}
func TestResetStaffPassword(t *testing.T) {
	s, dir, a, u, at, ut := resetFixture(t)
	p := filepath.Join(dir, "school_records.json")
	original := []byte(`{"links":{"` + u.ID + `":"STU-1"}}`)
	if err := os.WriteFile(p, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.ResetStaffPassword(a, u.ID, "TemporaryNew!123"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(ut); err == nil {
		t.Fatal("old session accepted")
	}
	if _, err := s.AuthenticateSession(at); err != nil {
		t.Fatal("admin session lost", err)
	}
	if _, _, err := s.Login(u.LoginID, "StudentOriginal!123", time.Hour); err == nil {
		t.Fatal("old password accepted")
	}
	next, tok, err := s.Login(u.LoginID, "TemporaryNew!123", time.Hour)
	if err != nil || next.ID != u.ID || !next.MustChangePassword {
		t.Fatal("temporary login failed", err)
	}
	actor, err := s.AuthenticateSession(tok)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(actor, "TemporaryNew!123", "StudentFinal!456"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(tok); err == nil {
		t.Fatal("temporary session still valid")
	}
	next, _, err = s.Login(u.LoginID, "StudentFinal!456", time.Hour)
	if err != nil || next.MustChangePassword {
		t.Fatal("final login failed", err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !bytes.Equal(b, original) {
		t.Fatal("school records changed", err)
	}
	b, err = os.ReadFile(filepath.Join(dir, "users.json"))
	if err != nil || bytes.Contains(b, []byte("TemporaryNew!123")) || bytes.Contains(b, []byte("StudentFinal!456")) {
		t.Fatal("plaintext password")
	}
}
func TestResetRejectsUnauthorizedAndInvalid(t *testing.T) {
	s, dir, a, u, _, ut := resetFixture(t)
	student, err := s.AuthenticateSession(ut)
	if err != nil {
		t.Fatal(err)
	}
	stale := a
	stale.AuthVersion--
	before, err := os.ReadFile(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		actor  User
		id, pw string
	}{{student, u.ID, "TemporaryNew!123"}, {stale, u.ID, "TemporaryNew!123"}, {a, a.ID, "TemporaryNew!123"}, {a, "missing", "TemporaryNew!123"}, {a, u.ID, "short"}, {a, u.ID, "StudentOriginal!123"}} {
		if err := s.ResetStaffPassword(x.actor, x.id, x.pw); err == nil {
			t.Fatal("invalid reset accepted")
		}
	}
	after, err := os.ReadFile(filepath.Join(dir, "users.json"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("rejected reset changed users")
	}
}
func TestOfflineAdminPasswordReset(t *testing.T) {
	s, _, a, u, at, ut := resetFixture(t)
	if err := s.ResetAdminPassword(a.ID, "AdminRecovered!456"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(at); err == nil {
		t.Fatal("old admin session accepted")
	}
	if _, err := s.AuthenticateSession(ut); err != nil {
		t.Fatal("student session invalidated", err)
	}
	if _, _, err := s.Login(a.LoginID, "AdminOriginal!123", time.Hour); err == nil {
		t.Fatal("old admin password accepted")
	}
	next, _, err := s.Login(a.LoginID, "AdminRecovered!456", time.Hour)
	if err != nil || next.ID != a.ID || next.Name != a.Name || next.MustChangePassword {
		t.Fatal("admin identity changed or login failed", err)
	}
	if err := s.ResetAdminPassword(u.ID, "AnotherPassword!789"); err == nil {
		t.Fatal("non-admin reset accepted")
	}
}
