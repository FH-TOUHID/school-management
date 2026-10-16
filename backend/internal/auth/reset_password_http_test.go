package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResetPasswordHTTPPermissions(t *testing.T) {
	s, _, a, student, at, ut := resetFixture(t)
	teacher, err := s.CreateStaffOrStudent("Teacher", "teacher01", "teacher", "TeacherOriginal!123")
	if err != nil {
		t.Fatal(err)
	}
	_, tt, err := s.Login(teacher.LoginID, "TeacherOriginal!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.AuthenticateSession(tt)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(u, "TeacherOriginal!123", "TeacherChanged!123"); err != nil {
		t.Fatal(err)
	}
	_, tt, err = s.Login(teacher.LoginID, "TeacherChanged!123", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHTTP(s, false)
	route := h.RequireRoles("admin")(h.ResetAccountPassword)
	call := func(token, id, pw, confirm string, want int) {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"userId": id, "password": pw, "confirmPassword": confirm})
		r := httptest.NewRequest(http.MethodPost, "/api/admin/users/reset-password", bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		route(w, r)
		if w.Code != want {
			t.Fatalf("expected %d got %d: %s", want, w.Code, w.Body.String())
		}
		if bytes.Contains(w.Body.Bytes(), []byte(pw)) || bytes.Contains(w.Body.Bytes(), []byte("passwordHash")) {
			t.Fatal("sensitive data in response")
		}
	}
	call("", student.ID, "NewTemporary!123", "NewTemporary!123", 401)
	call(ut, student.ID, "NewTemporary!123", "NewTemporary!123", 403)
	call(tt, student.ID, "NewTemporary!123", "NewTemporary!123", 403)
	call(at, a.ID, "NewTemporary!123", "NewTemporary!123", 403)
	call(at, student.ID, "NewTemporary!123", "Mismatch!123456", 400)
	call(at, "missing", "NewTemporary!123", "NewTemporary!123", 404)
	call(at, teacher.ID, "NewTemporary!123", "NewTemporary!123", 200)
	if _, err := s.AuthenticateSession(tt); err == nil {
		t.Fatal("old teacher session still valid")
	}
	next, _, err := s.Login(teacher.LoginID, "NewTemporary!123", time.Hour)
	if err != nil || next.ID != teacher.ID || !next.MustChangePassword {
		t.Fatal("teacher recovery failed", err)
	}
}
