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
)

func TestFlexibleRoutineAPI(t *testing.T) {
	store, e := storage.New(t.TempDir())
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
	_, e = a.CreateInitialAdmin("Admin", "admin", "AdminTesting!123")
	if e != nil {
		t.Fatal(e)
	}
	_, token, e := a.Login("admin", "AdminTesting!123", auth.SessionTTL)
	if e != nil {
		t.Fatal(e)
	}
	s := blank()
	s.Academics.Classes = []Class{{ID: "CLS-9", Name: "9", Sections: []string{"A", "B"}}}
	s.Academics.Subjects = []Subject{{ID: "SUB-1", Name: "Math", Code: "MAT", Category: "Core"}}
	s.Academics.ClassSubjects["9"] = []string{"SUB-1"}
	s.Teachers = []Teacher{{ID: "TCH-1", Name: "Teacher One", Status: "Active", JoiningDate: s.Academics.ActiveYear + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "A", SubjectID: "SUB-1"}, {ClassName: "9", Section: "B", SubjectID: "SUB-1"}}}, {ID: "TCH-2", Name: "Teacher Two", Status: "Active", JoiningDate: s.Academics.ActiveYear + "-01-01", Assignments: []Assignment{{ClassName: "9", Section: "B", SubjectID: "SUB-1"}}}}
	if e = store.Update(Collection, func([]byte) (any, error) { return s, nil }); e != nil {
		t.Fatal(e)
	}
	h := HTTP{Store: store, Auth: a, Mutex: &sync.Mutex{}}
	g := auth.NewHTTP(a, false)
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/operations/routine", g.RequireRoles("admin")(h.SaveRoutine))
	call := func(in routineRequest, want int) Operations {
		t.Helper()
		raw, _ := json.Marshal(in)
		req := httptest.NewRequest("PUT", "/api/operations/routine", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: auth.SessionCookie, Value: token})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("got %d want %d: %s", w.Code, want, w.Body.String())
		}
		var out Operations
		if want == 200 {
			if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	legacy := routineRequest{Entry: RoutineEntry{ClassName: "9", Section: "A", Weekday: 0, Period: 1, SubjectID: "SUB-1", TeacherID: "TCH-1", Room: "101"}}
	o := call(legacy, 200)
	custom := routineRequest{Revision: o.Revision, Entry: RoutineEntry{ClassName: "9", Section: "B", Weekday: 0, Period: 8, SubjectID: "SUB-1", TeacherID: "TCH-1", Room: "102", StartTime: "09:30", EndTime: "10:15"}}
	call(custom, 409)
	custom.Entry.TeacherID = "TCH-2"
	custom.Entry.Room = "101"
	call(custom, 409)
	custom.Entry.Room = "102"
	custom.Entry.EndTime = "09:00"
	call(custom, 400)
	custom.Entry.EndTime = "10:15"
	o = call(custom, 200)
	if len(o.Routine) != 2 || o.Routine[1].StartTime != "09:30" || o.Routine[1].EndTime != "10:15" {
		t.Fatal("custom time not stored")
	}
	custom.Revision = o.Revision
	custom.Entry = o.Routine[1]
	custom.Entry.StartTime = "10:15"
	custom.Entry.EndTime = "11:00"
	o = call(custom, 200)
	if len(o.Routine) != 2 || o.Routine[1].StartTime != "10:15" {
		t.Fatal("edit failed")
	}
	persisted, e := h.readOperations()
	if e != nil || len(persisted.Routine) != 2 || persisted.Routine[1].EndTime != "11:00" {
		t.Fatal("custom time not persisted", e)
	}
}
