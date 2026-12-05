package auth

import (
	"errors"
	"testing"
)

func TestDeleteSchoolLogin(t *testing.T) {
	s, _ := testService(t)
	admin, e := s.CreateInitialAdmin("Admin", "admin", "AdminTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	target, e := s.CreateStaffOrStudent("Mistake", "mistake", "student", "StudentTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	other, e := s.CreateStaffOrStudent("Other", "other", "teacher", "TeacherTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	_, token, e := s.Login("mistake", "StudentTesting!123", SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	_, otherToken, e := s.Login("other", "TeacherTesting!123", SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.DeleteSchoolLogin(admin.ID); !errors.Is(e, ErrProtectedAccount) {
		t.Fatalf("admin deletion: %v", e)
	}
	if e = s.DeleteSchoolLogin(target.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = s.AuthenticateSession(token); e == nil {
		t.Fatal("deleted session accepted")
	}
	if _, _, e = s.Login("mistake", "StudentTesting!123", SessionTTL); e == nil {
		t.Fatal("deleted login accepted")
	}
	if _, e = s.AuthenticateSession(otherToken); e != nil {
		t.Fatal("other session broken", e)
	}
	users, e := s.ListUsers()
	if e != nil || len(users) != 2 {
		t.Fatalf("unexpected users: %+v %v", users, e)
	}
	for _, u := range users {
		if u.ID != admin.ID && u.ID != other.ID {
			t.Fatal("unexpected account", u.ID)
		}
	}
	var sessions []Session
	if e = s.Store.Read("sessions", &sessions); e != nil {
		t.Fatal(e)
	}
	for _, v := range sessions {
		if v.UserID == target.ID {
			t.Fatal("deleted account session still stored")
		}
	}
	if e = s.DeleteSchoolLogin(target.ID); !errors.Is(e, ErrNoAccount) {
		t.Fatalf("missing account: %v", e)
	}
	if _, e = s.CreateStaffOrStudent("Replacement", "mistake", "student", "StudentTesting!123"); e != nil {
		t.Fatal("login ID not reusable", e)
	}
}
