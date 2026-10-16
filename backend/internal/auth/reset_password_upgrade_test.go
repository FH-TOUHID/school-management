package auth

import (
	"errors"
	"testing"
	"time"
)

// Exercise the actual deletion service added by the account/routine upgrade.
// This account is unlinked; linked-account protection belongs to the school HTTP layer.
func TestResetPasswordAfterAccountDeletion(t *testing.T) {
	s, _, admin, old, adminToken, oldToken := resetFixture(t)
	if err := s.ResetStaffPassword(admin, old.ID, "FirstRecovery!123"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(oldToken); err == nil {
		t.Fatal("old session accepted after reset")
	}
	_, resetToken, err := s.Login(old.LoginID, "FirstRecovery!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSchoolLogin(old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateSession(resetToken); err == nil {
		t.Fatal("deleted account session accepted")
	}
	replacement, err := s.CreateStaffOrStudent("New Student", old.LoginID, "student", "ReplacementPass!123")
	if err != nil {
		t.Fatal(err)
	}
	if replacement.ID == old.ID {
		t.Fatal("reused old account ID")
	}
	if err := s.ResetStaffPassword(admin, old.ID, "StaleSelection!123"); !errors.Is(err, ErrNoAccount) {
		t.Fatalf("reset of deleted ID: %v", err)
	}
	if _, _, err := s.Login(replacement.LoginID, "ReplacementPass!123", time.Hour); err != nil {
		t.Fatal("replacement account changed", err)
	}
	if _, _, err := s.Login(replacement.LoginID, "StaleSelection!123", time.Hour); err == nil {
		t.Fatal("stale reset altered replacement")
	}
	if _, err := s.AuthenticateSession(adminToken); err != nil {
		t.Fatal("admin session lost", err)
	}
}
