package school

import (
	"encoding/json"
	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestDeleteLoginAccountHTTP(t *testing.T) {
	store, e := storage.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = store.EnsureCollection(Collection); e != nil {
		t.Fatal(e)
	}
	a, e := auth.NewService(store)
	if e != nil {
		t.Fatal(e)
	}
	admin, e := a.CreateInitialAdmin("Admin", "admin", "AdminTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	student, e := a.CreateStaffOrStudent("Student", "student", "student", "StudentTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	_, adminToken, e := a.Login("admin", "AdminTesting!123", auth.SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	_, studentToken, e := a.Login("student", "StudentTesting!123", auth.SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	u, e := a.AuthenticateSession(studentToken)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.ChangePassword(u, "StudentTesting!123", "StudentTesting!456"); e != nil {
		t.Fatal(e)
	}
	_, studentToken, e = a.Login("student", "StudentTesting!456", auth.SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	s := blank()
	s.Links[student.ID] = "STU-1"
	if e = store.Update(Collection, func([]byte) (any, error) { return s, nil }); e != nil {
		t.Fatal(e)
	}
	h := HTTP{Store: store, Auth: a, Mutex: &sync.Mutex{}}
	g := auth.NewHTTP(a, false)
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/admin/users/{id}", g.RequireRoles("admin")(h.DeleteLoginAccount))
	call := func(id, token string, want int) {
		t.Helper()
		req := httptest.NewRequest("DELETE", "/api/admin/users/"+id, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body.String())
		}
	}
	call(student.ID, "", 401)
	call(student.ID, studentToken, 403)
	call(admin.ID, adminToken, 403)
	call(student.ID, adminToken, 409)
	if _, e = a.AuthenticateSession(studentToken); e != nil {
		t.Fatal("blocked deletion revoked session", e)
	}
	delete(s.Links, student.ID)
	s.Revision++
	if e = store.Update(Collection, func([]byte) (any, error) { return s, nil }); e != nil {
		t.Fatal(e)
	}
	before, _ := json.Marshal(s)
	call(student.ID, adminToken, 200)
	call(student.ID, adminToken, 404)
	var after Snapshot
	if e = store.Read(Collection, &after); e != nil {
		t.Fatal(e)
	}
	afterJSON, _ := json.Marshal(after)
	if string(before) != string(afterJSON) {
		t.Fatal("school data changed")
	}
	if _, e = a.AuthenticateSession(studentToken); e == nil {
		t.Fatal("deleted account session accepted")
	}
}
