package auth

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"example.com/school-management/backend/internal/storage"
)

func replacementFixture(t *testing.T) (*Service, string, PublicUser, PublicUser, string, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.CreateInitialAdmin("Old Administrator", "old-admin", "OldAdminSecret!123")
	if err != nil {
		t.Fatal(err)
	}
	teacher, err := s.CreateStaffOrStudent("Teacher", "teacher01", "teacher", "TeacherSecret!123")
	if err != nil {
		t.Fatal(err)
	}
	_, oldToken, err := s.Login(a.LoginID, "OldAdminSecret!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	_, staffToken, err := s.Login(teacher.LoginID, "TeacherSecret!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir, a, teacher, oldToken, staffToken
}

func readReplacementFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReplaceAdminHandover(t *testing.T) {
	s, dir, old, teacher, oldToken, staffToken := replacementFixture(t)
	staffBefore, err := s.getByID(teacher.ID)
	if err != nil {
		t.Fatal(err)
	}
	schoolFiles := []string{"school_records.json", "attendance_routine.json", "exams_results_notices.json"}
	for _, name := range schoolFiles {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(`{"revision":1}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	res, err := s.ReplaceAdmin(old.ID, "New Administrator", "new-admin", "NewAdminSecret!456")
	if err != nil {
		t.Fatal(err)
	}
	if res.SessionCleanupError != nil {
		t.Fatal(res.SessionCleanupError)
	}
	if res.Admin.ID == old.ID || res.Admin.Role != "admin" || res.Admin.LoginID != "new-admin" || res.Admin.MustChangePassword {
		t.Fatalf("invalid replacement: %+v", res.Admin)
	}
	count, err := s.FindAdminCount()
	if err != nil || count != 1 {
		t.Fatalf("expected one admin: %d %v", count, err)
	}
	if _, _, err := s.Login(old.LoginID, "OldAdminSecret!123", time.Hour); err == nil {
		t.Fatal("old admin login accepted")
	}
	if _, err := s.AuthenticateSession(oldToken); err == nil {
		t.Fatal("old session accepted")
	}
	if _, err := s.AuthenticateSession(staffToken); err != nil {
		t.Fatal("teacher session lost", err)
	}
	if u, _, err := s.Login("new-admin", "NewAdminSecret!456", time.Hour); err != nil || u.ID != res.Admin.ID {
		t.Fatal("new login failed", err)
	}
	if _, _, err := s.Login("new-admin", "OldAdminSecret!123", time.Hour); err == nil {
		t.Fatal("old password accepted")
	}
	staffAfter, err := s.getByID(teacher.ID)
	if err != nil || !reflect.DeepEqual(staffBefore, staffAfter) {
		t.Fatal("teacher changed", err)
	}
	var sessions []Session
	if err := s.Store.Read("sessions", &sessions); err != nil {
		t.Fatal(err)
	}
	for _, session := range sessions {
		if session.UserID == old.ID {
			t.Fatal("old session not purged")
		}
	}
	if bytes.Contains(readReplacementFile(t, dir, "users.json"), []byte("NewAdminSecret!456")) {
		t.Fatal("plaintext password")
	}
	for _, name := range schoolFiles {
		if !bytes.Equal(readReplacementFile(t, dir, name), []byte(`{"revision":1}`)) {
			t.Fatal("school file changed", name)
		}
	}
}

func TestReplaceAdminRejectsInvalidInputsWithoutChanges(t *testing.T) {
	s, dir, old, _, oldToken, _ := replacementFixture(t)
	cases := []struct{ name, id, login, password string }{
		{"stale identity", "not-current", "new-admin", "NewAdminSecret!456"},
		{"duplicate login", old.ID, "TEACHER01", "NewAdminSecret!456"},
		{"same login", old.ID, "OLD-ADMIN", "NewAdminSecret!456"},
		{"same password", old.ID, "new-admin", "OldAdminSecret!123"},
		{"short password", old.ID, "new-admin", "short"},
		{"invalid login", old.ID, "bad login", "NewAdminSecret!456"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := readReplacementFile(t, dir, "users.json")
			ss := readReplacementFile(t, dir, "sessions.json")
			if _, err := s.ReplaceAdmin(tc.id, "New Admin", tc.login, tc.password); err == nil {
				t.Fatal("invalid replacement accepted")
			}
			if !bytes.Equal(u, readReplacementFile(t, dir, "users.json")) || !bytes.Equal(ss, readReplacementFile(t, dir, "sessions.json")) {
				t.Fatal("files changed on rejection")
			}
		})
	}
	if _, err := s.AuthenticateSession(oldToken); err != nil {
		t.Fatal("old admin lost session", err)
	}
}

func TestReplaceAdminRequiresExactlyOneAdmin(t *testing.T) {
	dir := t.TempDir()
	store, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReplaceAdmin("missing", "New Admin", "new-admin", "NewAdminSecret!456"); err == nil {
		t.Fatal("accepted missing admin")
	}
	if !bytes.Equal(readReplacementFile(t, dir, "users.json"), []byte("[]\n")) {
		t.Fatal("empty store changed")
	}
}
