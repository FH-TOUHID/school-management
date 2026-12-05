package school

import "testing"

func TestFlexibleRoutineTimes(t *testing.T) {
	cases := []struct {
		name       string
		entry      RoutineEntry
		start, end int
		valid      bool
	}{
		{"legacy", RoutineEntry{Period: 3}, 645, 690, true},
		{"custom", RoutineEntry{Period: 8, StartTime: "14:10", EndTime: "14:35"}, 850, 875, true},
		{"partial", RoutineEntry{Period: 1, StartTime: "09:00"}, 0, 0, false},
		{"reverse", RoutineEntry{Period: 1, StartTime: "10:00", EndTime: "09:00"}, 0, 0, false},
		{"bad clock", RoutineEntry{Period: 1, StartTime: "24:00", EndTime: "24:30"}, 0, 0, false},
		{"bad format", RoutineEntry{Period: 1, StartTime: "9:00", EndTime: "10:00"}, 0, 0, false},
		{"legacy beyond five", RoutineEntry{Period: 6}, 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b, e := routineMinutes(c.entry)
			if (e == nil) != c.valid || c.valid && (a != c.start || b != c.end) {
				t.Fatalf("got %d %d %v", a, b, e)
			}
		})
	}
}
func TestFlexibleRoutineConflicts(t *testing.T) {
	base := RoutineEntry{Period: 1, Weekday: 0, AcademicYear: "2026", ClassName: "9", Section: "A", TeacherID: "T1", Room: "101"}
	overlap := RoutineEntry{Period: 7, Weekday: 0, AcademicYear: "2026", ClassName: "9", Section: "B", TeacherID: "T1", Room: "102", StartTime: "09:30", EndTime: "10:00"}
	if routineConflict(base, overlap) == "" {
		t.Fatal("teacher overlap accepted")
	}
	overlap.TeacherID = "T2"
	overlap.Room = "101"
	if routineConflict(base, overlap) == "" {
		t.Fatal("room overlap accepted")
	}
	overlap.Room = "102"
	overlap.Section = "A"
	if routineConflict(base, overlap) == "" {
		t.Fatal("section overlap accepted")
	}
	overlap.Section = "B"
	if routineConflict(base, overlap) != "" {
		t.Fatal("independent classes rejected")
	}
	overlap.TeacherID = "T1"
	overlap.StartTime = "09:45"
	if routineConflict(base, overlap) != "" {
		t.Fatal("adjacent classes rejected")
	}
	overlap.StartTime = "09:30"
	overlap.Weekday = 1
	if routineConflict(base, overlap) != "" {
		t.Fatal("different days rejected")
	}
	overlap.Weekday = 0
	overlap.TeacherID = "T2"
	overlap.Section = "A"
	overlap.Period = 1
	overlap.StartTime = "10:00"
	overlap.EndTime = "10:30"
	if routineConflict(base, overlap) == "" {
		t.Fatal("duplicate period number in section accepted")
	}
}
