package school

import (
	"bytes"
	"encoding/json"
	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDirectoryFlow(t *testing.T) {
	dir := t.TempDir()
	store, e := storage.New(dir)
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
	admin, e := a.CreateInitialAdmin("Admin Test", "admin", "AdminTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	_ = admin
	teacher, e := a.CreateStaffOrStudent("Teacher Test", "teacher", "teacher", "TeacherTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	student, e := a.CreateStaffOrStudent("Student Test", "student", "student", "StudentTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	login := func(id, password string) string {
		t.Helper()
		_, token, e := a.Login(id, password, auth.SessionTTL)
		if e != nil {
			t.Fatal(e)
		}
		return token
	}
	activate := func(id, password string) string {
		t.Helper()
		token := login(id, password)
		u, e := a.AuthenticateSession(token)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ChangePassword(u, password, password+"new"); e != nil {
			t.Fatal(e)
		}
		return login(id, password+"new")
	}
	adminToken := login("admin", "AdminTesting!123")
	teacherToken := activate("teacher", "TeacherTesting!123")
	studentToken := activate("student", "StudentTesting!123")
	h := HTTP{Store: store, Auth: a}
	guard := auth.NewHTTP(a, false)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/school", guard.RequireRoles("admin", "teacher", "student")(h.Get))
	mux.HandleFunc("PUT /api/school", guard.RequireRoles("admin")(h.Put))
	request := func(method, token string, payload any, want int) Snapshot {
		t.Helper()
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, "/api/school", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s status %d want %d: %s", method, w.Code, want, w.Body.String())
		}
		var out Snapshot
		if want == 200 {
			if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	request("GET", "", nil, 401)
	s := request("GET", adminToken, nil, 200)
	if len(s.Students) != 0 {
		t.Fatal("seeded unexpectedly")
	}
	s.Academics.Classes = []Class{{ID: "CLS-9", Name: "9", Sections: []string{"A", "B"}}}
	s.Academics.Subjects = []Subject{{ID: "SUB-1", Name: "Math", Code: "MAT", Category: "Core"}}
	s.Academics.ClassSubjects["9"] = []string{"SUB-1"}
	s.Students = []Student{{ID: "STU-1", Name: "Student Test", ClassName: "9", Section: "A", Roll: "1", Status: "Active", AcademicYear: s.Academics.ActiveYear, AdmissionDate: "2026-01-01", Email: "student@school.test"}, {ID: "STU-2", Name: "Other Student", ClassName: "9", Section: "B", Roll: "1", Status: "Active", AcademicYear: s.Academics.ActiveYear, AdmissionDate: "2026-01-01"}}
	s.Teachers = []Teacher{{ID: "TCH-1", Name: "Teacher Test", Status: "Active", JoiningDate: "2026-01-01", Assignments: []Assignment{{ClassName: "9", Section: "A", SubjectID: "SUB-1"}}}}
	s.Links[teacher.ID] = "TCH-1"
	s.Links[student.ID] = "STU-1"
	s = request("PUT", adminToken, s, 200)
	if s.Revision != 1 {
		t.Fatal("revision")
	}
	request("PUT", teacherToken, s, 403)
	request("PUT", studentToken, s, 403)
	teacherView := request("GET", teacherToken, nil, 200)
	if len(teacherView.Students) != 1 || teacherView.Students[0].Email != "" || len(teacherView.Teachers) != 1 || len(teacherView.Links) != 1 {
		t.Fatal("teacher scope")
	}
	studentView := request("GET", studentToken, nil, 200)
	if len(studentView.Students) != 1 || studentView.Students[0].ID != "STU-1" || len(studentView.Teachers) != 0 {
		t.Fatal("student scope")
	}
	stale := s
	stale.Revision = 0
	request("PUT", adminToken, stale, 409)
	// Server rejects dangling sections, duplicate rolls, invalid links, then accepts full transfer.
	s.Academics.Classes[0].Sections = []string{"B"}
	request("PUT", adminToken, s, 400)
	s.Students[0].Section = "B"
	s.Teachers[0].Assignments[0].Section = "B"
	request("PUT", adminToken, s, 400)
	s.Students[0].Roll = "2"
	s = request("PUT", adminToken, s, 200)
	if s.Revision != 2 {
		t.Fatal("transfer revision")
	}
	s.Students = s.Students[1:]
	request("PUT", adminToken, s, 400)
	newStore, e := storage.New(dir)
	if e != nil {
		t.Fatal(e)
	}
	persisted, e := (HTTP{Store: newStore, Auth: a}).read()
	if e != nil || len(persisted.Students) != 2 || persisted.Students[0].Section != "B" || persisted.Students[0].Roll != "2" {
		t.Fatalf("persistence %+v %v", persisted, e)
	}
}
