package school

import (
	"bytes"
	"encoding/json"
	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestOperationsFlow(t *testing.T) {
	dir := t.TempDir()
	store, e := storage.New(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{Collection, OperationsCollection} {
		if e = store.EnsureCollection(name); e != nil {
			t.Fatal(e)
		}
	}
	a, e := auth.NewService(store)
	if e != nil {
		t.Fatal(e)
	}
	_, e = a.CreateInitialAdmin("Admin Test", "admin", "AdminTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	teacher, e := a.CreateStaffOrStudent("Teacher Test", "teacher", "teacher", "TeacherTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	student, e := a.CreateStaffOrStudent("Student Test", "student", "student", "StudentTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	login := func(id, pw string) string {
		t.Helper()
		_, tok, e := a.Login(id, pw, auth.SessionTTL)
		if e != nil {
			t.Fatal(e)
		}
		return tok
	}
	activate := func(id, pw string) string {
		t.Helper()
		tok := login(id, pw)
		u, e := a.AuthenticateSession(tok)
		if e != nil {
			t.Fatal(e)
		}
		if e = a.ChangePassword(u, pw, pw+"new"); e != nil {
			t.Fatal(e)
		}
		return login(id, pw+"new")
	}
	adminToken := login("admin", "AdminTesting!123")
	teacherToken := activate("teacher", "TeacherTesting!123")
	studentToken := activate("student", "StudentTesting!123")
	h := HTTP{Store: store, Auth: a, Mutex: &sync.Mutex{}}
	g := auth.NewHTTP(a, false)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/school", g.RequireRoles("admin")(h.Put))
	mux.HandleFunc("GET /api/operations", g.RequireRoles("admin", "teacher", "student")(h.GetOperations))
	mux.HandleFunc("PUT /api/operations/attendance", g.RequireRoles("teacher")(h.SaveAttendance))
	mux.HandleFunc("PUT /api/operations/routine", g.RequireRoles("admin")(h.SaveRoutine))
	mux.HandleFunc("DELETE /api/operations/routine", g.RequireRoles("admin")(h.DeleteRoutine))
	call := func(method, path, token string, payload any, want int) []byte {
		t.Helper()
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: token})
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	op := func(method, path, token string, payload any, want int) Operations {
		t.Helper()
		b := call(method, path, token, payload, want)
		var out Operations
		if want == 200 {
			if e := json.Unmarshal(b, &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	day := time.Now().In(time.FixedZone("BD", 6*3600)).Format("2006-01-02")
	year := day[:4]
	s := blank()
	s.Academics.ActiveYear = year
	s.Academics.Years = []string{year}
	s.Academics.Classes = []Class{{ID: "CLS-9", Name: "9", Sections: []string{"A", "B", "C"}}}
	s.Academics.Subjects = []Subject{{ID: "SUB-1", Name: "Math", Code: "MAT", Category: "Core"}}
	s.Academics.ClassSubjects["9"] = []string{"SUB-1"}
	s.Students = []Student{{ID: "STU-1", Name: "Student One", Status: "Active", ClassName: "9", Section: "A", Roll: "1", AcademicYear: year, AdmissionDate: year + "-01-01"}, {ID: "STU-2", Name: "Student Two", Status: "Active", ClassName: "9", Section: "A", Roll: "2", AcademicYear: year, AdmissionDate: year + "-01-01"}, {ID: "STU-3", Name: "Student Three", Status: "Active", ClassName: "9", Section: "B", Roll: "1", AcademicYear: year, AdmissionDate: year + "-01-01"}}
	s.Teachers = []Teacher{{ID: "TCH-1", Name: "Teacher One", Status: "Active", JoiningDate: year + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "A", SubjectID: "SUB-1"}, {ClassName: "9", Section: "B", SubjectID: "SUB-1"}}}, {ID: "TCH-2", Name: "Teacher Two", Status: "Active", JoiningDate: year + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "C", SubjectID: "SUB-1"}}}}
	s.Links[teacher.ID] = "TCH-1"
	s.Links[student.ID] = "STU-1"
	if e = json.Unmarshal(call("PUT", "/api/school", adminToken, s, 200), &s); e != nil {
		t.Fatal(e)
	}
	op("GET", "/api/operations", "", nil, 401)
	o := op("GET", "/api/operations", adminToken, nil, 200)
	if len(o.Attendance) != 0 || len(o.Routine) != 0 {
		t.Fatal("unexpected seed")
	}
	in := attendanceRequest{Revision: 0, Date: day, ClassName: "9", Section: "A", Records: []attendanceInput{{"STU-1", "present"}, {"STU-2", "late"}}}
	op("PUT", "/api/operations/attendance", "", in, 401)
	op("PUT", "/api/operations/attendance", adminToken, in, 403)
	op("PUT", "/api/operations/attendance", studentToken, in, 403)
	bad := in
	bad.Section = "C"
	op("PUT", "/api/operations/attendance", teacherToken, bad, 403)
	bad = in
	bad.Records = []attendanceInput{{"STU-3", "present"}}
	op("PUT", "/api/operations/attendance", teacherToken, bad, 403)
	bad = in
	bad.Records = []attendanceInput{{"STU-1", "nonsense"}}
	op("PUT", "/api/operations/attendance", teacherToken, bad, 400)
	bad = in
	bad.Records = []attendanceInput{{"STU-1", "present"}, {"STU-1", "late"}}
	op("PUT", "/api/operations/attendance", teacherToken, bad, 400)
	o = op("PUT", "/api/operations/attendance", teacherToken, in, 200)
	if len(o.Attendance) != 2 || o.Revision != 1 {
		t.Fatal("attendance save")
	}
	op("PUT", "/api/operations/attendance", teacherToken, in, 409)
	in.Revision = 1
	in.Records = []attendanceInput{{"STU-1", "absent"}}
	// Admin must not change existing attendance even with a valid revision.
	op("PUT", "/api/operations/attendance", adminToken, in, 403)
	// A direct handler call also rejects admin, independent of route middleware.
	body, _ := json.Marshal(in)
	req := httptest.NewRequest("PUT", "/api/operations/attendance", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: adminToken})
	response := httptest.NewRecorder()
	h.SaveAttendance(response, req)
	if response.Code != 403 {
		t.Fatalf("direct handler accepted admin: %d", response.Code)
	}
	unchanged := op("GET", "/api/operations", adminToken, nil, 200)
	if unchanged.Revision != 1 || len(unchanged.Attendance) != 2 || unchanged.Attendance[0].Status != "present" {
		t.Fatal("rejected admin request changed attendance")
	}
	o = op("PUT", "/api/operations/attendance", teacherToken, in, 200)
	if len(o.Attendance) != 2 || o.Revision != 2 {
		t.Fatal("duplicate or lost attendance")
	}
	adminView := op("GET", "/api/operations", adminToken, nil, 200)
	if adminView.Revision != 2 || len(adminView.Attendance) != 2 || adminView.Attendance[0].Status != "absent" || adminView.Attendance[0].MarkedBy != teacher.ID {
		t.Fatal("admin overview missing teacher correction or actor")
	}
	studentView := op("GET", "/api/operations", studentToken, nil, 200)
	if len(studentView.Attendance) != 1 || studentView.Attendance[0].Status != "absent" || studentView.Attendance[0].MarkedBy != "" {
		t.Fatal("student scope")
	}
	r := routineRequest{Revision: 2, Entry: RoutineEntry{ClassName: "9", Section: "A", Weekday: 1, Period: 1, SubjectID: "SUB-1", TeacherID: "TCH-1", Room: "101"}}
	op("PUT", "/api/operations/routine", teacherToken, r, 403)
	o = op("PUT", "/api/operations/routine", adminToken, r, 200)
	if len(o.Routine) != 1 || o.Routine[0].ID == "" {
		t.Fatal("routine save")
	}
	id := o.Routine[0].ID
	r.Revision = o.Revision
	op("PUT", "/api/operations/routine", adminToken, r, 409)
	r.Entry.Section = "B"
	op("PUT", "/api/operations/routine", adminToken, r, 409)
	r.Entry.Section = "C"
	op("PUT", "/api/operations/routine", adminToken, r, 400)
	r.Entry.TeacherID = "TCH-2"
	op("PUT", "/api/operations/routine", adminToken, r, 409)
	r.Entry.Room = "102"
	o = op("PUT", "/api/operations/routine", adminToken, r, 200)
	tv := op("GET", "/api/operations", teacherToken, nil, 200)
	sv := op("GET", "/api/operations", studentToken, nil, 200)
	if len(tv.Routine) != 1 || len(sv.Routine) != 1 || sv.Routine[0].ID != id {
		t.Fatal("routine scope")
	}
	// Directory changes cannot invalidate a persisted timetable or erase a student's history.
	invalid := s
	invalid.Teachers = append([]Teacher(nil), s.Teachers...)
	invalid.Teachers[0].Assignments = []Assignment{}
	call("PUT", "/api/school", adminToken, invalid, 409)
	invalid = s
	invalid.Students = append([]Student(nil), s.Students[0], s.Students[2])
	call("PUT", "/api/school", adminToken, invalid, 409)
	r.Revision = o.Revision
	r.Entry = o.Routine[0]
	r.Entry.Period = 2
	o = op("PUT", "/api/operations/routine", adminToken, r, 200)
	if len(o.Routine) != 2 || o.Routine[0].Period != 2 {
		t.Fatal("edit routine")
	}
	op("DELETE", "/api/operations/routine", studentToken, deleteRequest{Revision: o.Revision, ID: id}, 403)
	o = op("DELETE", "/api/operations/routine", adminToken, deleteRequest{Revision: o.Revision, ID: id}, 200)
	// Transfer does not rewrite the original section on an attendance record.
	s.Students[0].Section = "B"
	s.Students[0].Roll = "2"
	if e = json.Unmarshal(call("PUT", "/api/school", adminToken, s, 200), &s); e != nil {
		t.Fatal(e)
	}
	sv = op("GET", "/api/operations", studentToken, nil, 200)
	if len(sv.Attendance) != 1 || sv.Attendance[0].Section != "A" || len(sv.Routine) != 0 {
		t.Fatal("historical attendance or transferred scope")
	}
	in.Revision = o.Revision
	in.Section = "B"
	op("PUT", "/api/operations/attendance", teacherToken, in, 409)
	fresh, e := storage.New(dir)
	if e != nil {
		t.Fatal(e)
	}
	persisted, e := (HTTP{Store: fresh, Auth: a}).readOperations()
	if e != nil || len(persisted.Attendance) != 2 || len(persisted.Routine) != 1 || persisted.Revision != o.Revision {
		t.Fatalf("persistence failed: %+v %v", persisted, e)
	}
}
