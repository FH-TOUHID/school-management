package school

import (
	"bytes"
	"encoding/json"
	"example.com/school-management/backend/internal/storage"
	"testing"
)

func TestDemoSeed(t *testing.T) {
	names := []string{"users", "sessions", Collection, OperationsCollection, AssessmentCollection, "demo_notes"}
	for _, tc := range []struct {
		name     string
		existing bool
	}{{"fresh", false}, {"existing", true}} {
		t.Run(tc.name, func(t *testing.T) {
			st, e := storage.New(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			for _, n := range names {
				if e = st.EnsureCollection(n); e != nil {
					t.Fatal(e)
				}
			}
			if tc.existing {
				if e = st.Update("users", func([]byte) (any, error) { return []string{"existing"}, nil }); e != nil {
					t.Fatal(e)
				}
			}
			seeded, e := SeedDemo(st, names)
			if e != nil {
				t.Fatal(e)
			}
			if seeded == tc.existing {
				t.Fatal("unexpected seed decision")
			}
			var raw json.RawMessage
			if e = st.Read(Collection, &raw); e != nil {
				t.Fatal(e)
			}
			if tc.existing {
				if !bytes.Equal(raw, []byte("[]")) {
					t.Fatal("existing installation modified")
				}
				return
			}
			s, e := decode(raw)
			if e != nil {
				t.Fatal(e)
			}
			if e = validate(s, nil); e != nil {
				t.Fatal(e)
			}
			if len(s.Students) != 24 || len(s.Teachers) != 6 || len(s.Links) != 0 {
				t.Fatal("unexpected directory data")
			}
			for _, n := range []string{"users", "sessions"} {
				if e = st.Read(n, &raw); e != nil || !bytes.Equal(raw, []byte("[]")) {
					t.Fatal("authentication modified", e)
				}
			}
			if e = st.Read(OperationsCollection, &raw); e != nil {
				t.Fatal(e)
			}
			o, e := decodeOperations(raw)
			if e != nil {
				t.Fatal(e)
			}
			if len(o.Attendance) != 120 || len(o.Routine) != 90 {
				t.Fatal("unexpected operation counts")
			}
			for i, r := range o.Routine {
				if e = validRoutine(s, r); e != nil {
					t.Fatal(e)
				}
				for _, prev := range o.Routine[:i] {
					if msg := routineConflict(prev, r); msg != "" {
						t.Fatal(msg)
					}
				}
			}
			for _, r := range o.Attendance {
				student, ok := studentByID(s, r.StudentID)
				if !ok || student.ClassName != r.ClassName || student.Section != r.Section || student.AcademicYear != r.AcademicYear {
					t.Fatal("bad attendance reference")
				}
			}
			if e = st.Read(AssessmentCollection, &raw); e != nil {
				t.Fatal(e)
			}
			a, e := decodeAssessment(raw)
			if e != nil {
				t.Fatal(e)
			}
			if len(a.Exams) != 6 || len(a.Notices) != 4 {
				t.Fatal("unexpected assessment counts")
			}
			for _, ex := range a.Exams {
				for _, student := range ex.Roster {
					if _, ok := resultFor(ex, a.Marks, student.ID); !ok {
						t.Fatal("incomplete result")
					}
				}
			}
			if e = st.Update(Collection, func(b []byte) (any, error) { d, e := decode(b); d.Revision++; return d, e }); e != nil {
				t.Fatal(e)
			}
			seeded, e = SeedDemo(st, names)
			if e != nil || seeded {
				t.Fatal("reseeded", e)
			}
			if e = st.Read(Collection, &raw); e != nil {
				t.Fatal(e)
			}
			s, e = decode(raw)
			if e != nil || s.Revision != 1 {
				t.Fatal("existing edit lost", e)
			}
		})
	}
}
