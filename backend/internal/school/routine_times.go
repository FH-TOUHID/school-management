package school

import (
	"errors"
	"strings"
	"time"
)

// Legacy schedules have no time fields; retain their original exact timings.
func routineMinutes(r RoutineEntry) (int, int, error) {
	if r.Period < 1 || r.Period > 24 {
		return 0, 0, errors.New("Period number must be between 1 and 24")
	}
	start, end := r.StartTime, r.EndTime
	if start == "" && end == "" {
		legacy := [][2]string{{"09:00", "09:45"}, {"09:45", "10:30"}, {"10:45", "11:30"}, {"11:30", "12:15"}, {"12:45", "13:30"}}
		if r.Period > len(legacy) {
			return 0, 0, errors.New("Start and end times are required for this period")
		}
		start, end = legacy[r.Period-1][0], legacy[r.Period-1][1]
	}
	parse := func(value string) (int, error) {
		v, e := time.Parse("15:04", value)
		if e != nil || len(value) != 5 || v.Format("15:04") != value {
			return 0, errors.New("Use valid HH:MM start and end times")
		}
		return v.Hour()*60 + v.Minute(), nil
	}
	a, e := parse(start)
	if e != nil {
		return 0, 0, e
	}
	b, e := parse(end)
	if e != nil {
		return 0, 0, e
	}
	if b <= a {
		return 0, 0, errors.New("End time must be later than start time on the same day")
	}
	return a, b, nil
}
func routineConflict(old, entry RoutineEntry) string {
	if old.Weekday != entry.Weekday || old.AcademicYear != entry.AcademicYear {
		return ""
	}
	sameSection := old.ClassName == entry.ClassName && old.Section == entry.Section
	if sameSection && old.Period == entry.Period {
		return "This section already has this period number"
	}
	a, b, e := routineMinutes(old)
	c, d, f := routineMinutes(entry)
	if e != nil || f != nil {
		return "Existing or requested timetable contains invalid times; correct them first"
	}
	if a >= d || c >= b {
		return ""
	}
	if sameSection {
		return "This section already has an overlapping class"
	}
	if old.TeacherID == entry.TeacherID {
		return "Teacher already has an overlapping class"
	}
	if entry.Room != "" && strings.EqualFold(strings.TrimSpace(old.Room), strings.TrimSpace(entry.Room)) {
		return "Room already booked during this time"
	}
	return ""
}
