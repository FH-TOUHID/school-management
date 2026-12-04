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

func TestAssessmentFlow(t *testing.T) {
	dir := t.TempDir()
	store, e := storage.New(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{Collection, OperationsCollection, AssessmentCollection} {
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
	mux.HandleFunc("GET /api/assessments", g.RequireRoles("admin", "teacher", "student")(h.GetAssessment))
	mux.HandleFunc("POST /api/assessments", g.RequireRoles("admin", "teacher")(h.SaveAssessment))
	mux.HandleFunc("GET /api/operations", g.RequireRoles("admin", "teacher", "student")(h.GetOperations))
	mux.HandleFunc("PUT /api/operations/attendance", g.RequireRoles("admin", "teacher")(h.SaveAttendance))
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
	day := time.Now().In(time.FixedZone("BD", 6*3600)).Format("2006-01-02")
	year := day[:4]
	s := blank()
	s.Academics.ActiveYear = year
	s.Academics.Years = []string{year}
	s.Academics.Classes = []Class{{ID: "CLS-9", Name: "9", Sections: []string{"A", "B", "C"}}}
	s.Academics.Subjects = []Subject{{ID: "SUB-1", Name: "Math", Code: "MAT", Category: "Core"}}
	s.Academics.Subjects = append(s.Academics.Subjects, Subject{ID: "SUB-2", Name: "English", Code: "ENG", Category: "Core"})
	s.Academics.ClassSubjects["9"] = []string{"SUB-1", "SUB-2"}
	s.Students = []Student{{ID: "STU-1", Name: "Student One", Status: "Active", ClassName: "9", Section: "A", Roll: "1", AcademicYear: year, AdmissionDate: year + "-01-01"}, {ID: "STU-2", Name: "Student Two", Status: "Active", ClassName: "9", Section: "A", Roll: "2", AcademicYear: year, AdmissionDate: year + "-01-01"}, {ID: "STU-3", Name: "Student Three", Status: "Active", ClassName: "9", Section: "B", Roll: "1", AcademicYear: year, AdmissionDate: year + "-01-01"}}
	s.Teachers = []Teacher{{ID: "TCH-1", Name: "Teacher One", Status: "Active", JoiningDate: year + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "A", SubjectID: "SUB-1"}, {ClassName: "9", Section: "B", SubjectID: "SUB-1"}}}, {ID: "TCH-2", Name: "Teacher Two", Status: "Active", JoiningDate: year + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "C", SubjectID: "SUB-1"}}}}
	s.Links[teacher.ID] = "TCH-1"
	s.Links[student.ID] = "STU-1"
	if e = json.Unmarshal(call("PUT", "/api/school", adminToken, s, 200), &s); e != nil {
		t.Fatal(e)
	}

	get := func(token string) assessmentResponse {
		t.Helper()
		var out assessmentResponse
		if e := json.Unmarshal(call("GET", "/api/assessments", token, nil, 200), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	post := func(token string, q assessmentRequest, want int) assessmentResponse {
		t.Helper()
		var out assessmentResponse
		b := call("POST", "/api/assessments", token, q, want)
		if want == 200 {
			if e := json.Unmarshal(b, &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	call("GET", "/api/assessments", "", nil, 401)
	if len(get(adminToken).Exams) != 0 {
		t.Fatal("unexpected automatic seed")
	}
	q := assessmentRequest{Action: "createExam", Exam: &Exam{Name: "Annual Exam", ClassName: "9", Section: "A", AcademicYear: year}}
	post(studentToken, q, 403)
	post(teacherToken, q, 403)
	out := post(adminToken, q, 200)
	id := out.Exams[0].ID
	if len(out.Exams[0].Roster) != 2 || len(out.Exams[0].Subjects) != 2 {
		t.Fatal("wrong frozen roster")
	}
	if len(get(studentToken).Exams) != 0 {
		t.Fatal("draft exposed")
	}
	post(adminToken, q, 409)
	q.Revision = out.Revision
	post(adminToken, q, 409)
	post(adminToken, assessmentRequest{Revision: out.Revision, Action: "publishExam", ID: id, Published: true}, 409)
	post(teacherToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-1|SUB-2": "95"}}, 403)
	post(teacherToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-3|SUB-1": "90"}}, 400)
	post(adminToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-1|SUB-1": "101"}}, 400)
	out = post(teacherToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-1|SUB-1": "80", "STU-2|SUB-1": "32"}}, 200)
	if len(out.Exams[0].Subjects) != 1 || len(out.Results) != 0 {
		t.Fatal("teacher data not scoped")
	}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-1|SUB-2": "70", "STU-2|SUB-2": "90"}}, 200)
	if out.Results[id+"|STU-1"].GPA != 4.5 || out.Results[id+"|STU-2"].Letter != "F" {
		t.Fatal("wrong result calculation")
	}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "publishExam", ID: id, Published: true}, 200)
	studentView := get(studentToken)
	if len(studentView.Exams) != 1 || len(studentView.Exams[0].Roster) != 1 || len(studentView.Marks) != 2 || len(studentView.Results) != 1 || studentView.Results[id+"|STU-1"].Total != 150 {
		t.Fatal("student data leak or wrong result")
	}
	post(teacherToken, assessmentRequest{Revision: out.Revision, Action: "marks", ID: id, Updates: map[string]string{"STU-1|SUB-1": "99"}}, 409)
	post(adminToken, assessmentRequest{Revision: out.Revision, Action: "deleteExam", ID: id}, 409)
	// Changing school records does not rewrite an existing exam snapshot.
	s.Students[0].Section = "B"
	s.Students[0].Roll = "2"
	if e = json.Unmarshal(call("PUT", "/api/school", adminToken, s, 200), &s); e != nil {
		t.Fatal(e)
	}
	studentView = get(studentToken)
	if len(studentView.Exams) != 1 || studentView.Exams[0].Section != "A" {
		t.Fatal("historical exam lost after transfer")
	}
	// Referenced students cannot be deleted (remove link first to isolate the reference guard).
	deleted := s
	deleted.Links = map[string]string{teacher.ID: "TCH-1"}
	deleted.Students = append([]Student{}, s.Students[1:]...)
	call("PUT", "/api/school", adminToken, deleted, 409)
	notice := Notice{Title: "Staff meeting", Body: "Teachers must attend the meeting.", Category: "Staff", Audience: "Teachers", Published: true}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "saveNotice", Notice: &notice}, 200)
	nid := out.Notices[0].ID
	if len(get(teacherToken).Notices) != 1 || len(get(studentToken).Notices) != 0 {
		t.Fatal("audience leak")
	}
	notice.ID = nid
	notice.Published = false
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "saveNotice", ID: nid, Notice: &notice}, 200)
	if len(get(teacherToken).Notices) != 0 {
		t.Fatal("draft notice leaked")
	}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "deleteNotice", ID: nid}, 200)
	if len(out.Notices) != 0 {
		t.Fatal("notice delete failed")
	}
	reopened, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	h2 := HTTP{Store: reopened, Auth: a, Mutex: &sync.Mutex{}}
	saved, err := h2.readAssessment()
	if err != nil || len(saved.Exams) != 1 || !saved.Exams[0].Published || saved.Marks[id+"|STU-1|SUB-1"] != "80" {
		t.Fatalf("persistence failed: %v", err)
	}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "publishExam", ID: id, Published: false}, 200)
	if len(get(studentToken).Exams) != 0 {
		t.Fatal("unpublished results exposed")
	}
	out = post(adminToken, assessmentRequest{Revision: out.Revision, Action: "deleteExam", ID: id}, 200)
	if len(out.Exams) != 0 || len(out.Marks) != 0 {
		t.Fatal("exam delete failed")
	}
}
