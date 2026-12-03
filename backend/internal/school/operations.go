package school

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"example.com/school-management/backend/internal/auth"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const OperationsCollection = "attendance_routine"

type AttendanceRecord struct {
	StudentID    string `json:"studentId"`
	Date         string `json:"date"`
	Status       string `json:"status"`
	ClassName    string `json:"className"`
	Section      string `json:"section"`
	AcademicYear string `json:"academicYear"`
	MarkedBy     string `json:"markedBy,omitempty"`
}
type RoutineEntry struct {
	ID           string `json:"id"`
	ClassName    string `json:"className"`
	Section      string `json:"section"`
	Weekday      int    `json:"weekday"`
	Period       int    `json:"period"`
	SubjectID    string `json:"subjectId"`
	TeacherID    string `json:"teacherId"`
	Room         string `json:"room"`
	AcademicYear string `json:"academicYear,omitempty"`
}
type Operations struct {
	Revision   int                `json:"revision"`
	Attendance []AttendanceRecord `json:"attendance"`
	Routine    []RoutineEntry     `json:"routine"`
}
type attendanceInput struct {
	StudentID string `json:"studentId"`
	Status    string `json:"status"`
}
type attendanceRequest struct {
	Revision  int               `json:"revision"`
	Date      string            `json:"date"`
	ClassName string            `json:"className"`
	Section   string            `json:"section"`
	Records   []attendanceInput `json:"records"`
}
type routineRequest struct {
	Revision int          `json:"revision"`
	Entry    RoutineEntry `json:"entry"`
}
type deleteRequest struct {
	Revision int    `json:"revision"`
	ID       string `json:"id"`
}

func decodeOperations(raw []byte) (Operations, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
		return Operations{Attendance: []AttendanceRecord{}, Routine: []RoutineEntry{}}, nil
	}
	var o Operations
	e := json.Unmarshal(raw, &o)
	if e == nil && (o.Attendance == nil || o.Routine == nil || o.Revision < 0) {
		e = errors.New("invalid operations snapshot")
	}
	return o, e
}
func (h HTTP) readOperations() (Operations, error) {
	var raw json.RawMessage
	if e := h.Store.Read(OperationsCollection, &raw); e != nil {
		return Operations{}, e
	}
	return decodeOperations(raw)
}
func (h HTTP) lock() func() {
	if h.Mutex != nil {
		h.Mutex.Lock()
		return h.Mutex.Unlock
	}
	return func() {}
}
func sectionExists(s Snapshot, c, sec string) bool {
	for _, x := range s.Academics.Classes {
		if x.Name == c && has(x.Sections, sec) {
			return true
		}
	}
	return false
}
func studentByID(s Snapshot, id string) (Student, bool) {
	for _, st := range s.Students {
		if st.ID == id {
			return st, true
		}
	}
	return Student{}, false
}
func teacherByID(s Snapshot, id string) (Teacher, bool) {
	for _, t := range s.Teachers {
		if t.ID == id && t.Status == "Active" {
			return t, true
		}
	}
	return Teacher{}, false
}
func assigned(t Teacher, c, sec, sub string) bool {
	for _, a := range t.Assignments {
		if a.ClassName == c && a.Section == sec && (sub == "" || a.SubjectID == sub) {
			return true
		}
	}
	return false
}
func scopeOperations(o Operations, s Snapshot, u auth.User) Operations {
	if u.Role == "admin" {
		return o
	}
	out := Operations{Revision: o.Revision, Attendance: []AttendanceRecord{}, Routine: []RoutineEntry{}}
	pid := s.Links[u.ID]
	if u.Role == "student" {
		st, ok := studentByID(s, pid)
		if !ok || st.Status != "Active" {
			return out
		}
		for _, a := range o.Attendance {
			if a.StudentID == pid {
				a.MarkedBy = ""
				out.Attendance = append(out.Attendance, a)
			}
		}
		for _, r := range o.Routine {
			if r.ClassName == st.ClassName && r.Section == st.Section && r.AcademicYear == st.AcademicYear {
				out.Routine = append(out.Routine, r)
			}
		}
	}
	if u.Role == "teacher" {
		t, ok := teacherByID(s, pid)
		if !ok {
			return out
		}
		for _, a := range o.Attendance {
			st, ok := studentByID(s, a.StudentID)
			if ok && st.Status == "Active" && assigned(t, st.ClassName, st.Section, "") && assigned(t, a.ClassName, a.Section, "") {
				a.MarkedBy = ""
				out.Attendance = append(out.Attendance, a)
			}
		}
		for _, r := range o.Routine {
			if r.TeacherID == pid && r.AcademicYear == s.Academics.ActiveYear {
				out.Routine = append(out.Routine, r)
			}
		}
	}
	return out
}
func (h HTTP) operationUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	c, e := r.Cookie(auth.SessionCookie)
	if e != nil {
		fail(w, 401, "Please log in")
		return auth.User{}, false
	}
	u, e := h.Auth.AuthenticateSession(c.Value)
	if e != nil {
		fail(w, 401, "Please log in")
		return auth.User{}, false
	}
	if u.MustChangePassword {
		fail(w, 403, "Password change required")
		return auth.User{}, false
	}
	return u, true
}
func (h HTTP) operationState(w http.ResponseWriter) (Snapshot, Operations, bool) {
	s, e := h.read()
	if e != nil {
		fail(w, 500, "Could not read school records")
		return s, Operations{}, false
	}
	o, e := h.readOperations()
	if e != nil {
		fail(w, 500, "Could not read attendance and routine records")
		return s, o, false
	}
	return s, o, true
}
func (h HTTP) GetOperations(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	defer h.lock()()
	s, o, ok := h.operationState(w)
	if ok {
		send(w, 200, scopeOperations(o, s, u))
	}
}
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		fail(w, 415, "JSON required")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil {
		fail(w, 400, "Invalid request JSON")
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		fail(w, 400, "Only one JSON object allowed")
		return false
	}
	return true
}
func (h HTTP) commitOperations(w http.ResponseWriter, s Snapshot, o Operations, u auth.User) {
	o.Revision++
	e := h.Store.Update(OperationsCollection, func(raw []byte) (any, error) {
		old, e := decodeOperations(raw)
		if e != nil {
			return nil, e
		}
		if old.Revision != o.Revision-1 {
			return nil, conflict
		}
		return o, nil
	})
	if errors.Is(e, conflict) {
		fail(w, 409, e.Error())
		return
	}
	if e != nil {
		fail(w, 500, "Could not save records")
		return
	}
	send(w, 200, scopeOperations(o, s, u))
}
func (h HTTP) SaveAttendance(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	if u.Role != "admin" && u.Role != "teacher" {
		fail(w, 403, "Only staff can mark attendance")
		return
	}
	var in attendanceRequest
	if !decodeBody(w, r, &in) {
		return
	}
	defer h.lock()()
	s, o, ok := h.operationState(w)
	if !ok {
		return
	}
	if in.Revision != o.Revision {
		fail(w, 409, conflict.Error())
		return
	}
	if !sectionExists(s, in.ClassName, in.Section) || !dateOK(in.Date, false) || !strings.HasPrefix(in.Date, s.Academics.ActiveYear+"-") || in.Date > time.Now().In(time.FixedZone("BD", 6*3600)).Format("2006-01-02") || len(in.Records) == 0 {
		fail(w, 400, "Choose a valid section and date in the active academic year (not in the future)")
		return
	}
	if u.Role == "teacher" {
		t, ok := teacherByID(s, s.Links[u.ID])
		if !ok || !assigned(t, in.ClassName, in.Section, "") {
			fail(w, 403, "This section is not assigned to you")
			return
		}
	}
	seen := map[string]bool{}
	next := []AttendanceRecord{}
	for _, row := range in.Records {
		st, ok := studentByID(s, row.StudentID)
		if !ok || st.Status != "Active" || st.ClassName != in.ClassName || st.Section != in.Section || st.AcademicYear != s.Academics.ActiveYear {
			fail(w, 403, "Student is not in the selected active roster")
			return
		}
		if seen[row.StudentID] || !has([]string{"present", "absent", "late", "leave"}, row.Status) {
			fail(w, 400, "Duplicate student or invalid attendance status")
			return
		}
		seen[row.StudentID] = true
		next = append(next, AttendanceRecord{StudentID: st.ID, Date: in.Date, Status: row.Status, ClassName: st.ClassName, Section: st.Section, AcademicYear: st.AcademicYear, MarkedBy: u.ID})
	}
	for _, old := range o.Attendance {
		if old.Date == in.Date && seen[old.StudentID] {
			if old.ClassName != in.ClassName || old.Section != in.Section {
				fail(w, 409, "Historical attendance in a former section is read-only")
				return
			}
			continue
		}
		next = append(next, old)
	}
	o.Attendance = next
	h.commitOperations(w, s, o, u)
}
func validRoutine(s Snapshot, r RoutineEntry) error {
	if !sectionExists(s, r.ClassName, r.Section) || r.Weekday < 0 || r.Weekday > 4 || r.Period < 1 || r.Period > 5 || len([]rune(r.Room)) > 20 || r.AcademicYear != s.Academics.ActiveYear || !has(s.Academics.ClassSubjects[r.ClassName], r.SubjectID) {
		return errors.New("Invalid section, subject, period, room or academic year")
	}
	t, ok := teacherByID(s, r.TeacherID)
	if !ok || !assigned(t, r.ClassName, r.Section, r.SubjectID) {
		return errors.New("Teacher must be active and assigned to this class, section and subject")
	}
	return nil
}
func (h HTTP) SaveRoutine(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	if u.Role != "admin" {
		fail(w, 403, "Only administrators can edit the routine")
		return
	}
	var in routineRequest
	if !decodeBody(w, r, &in) {
		return
	}
	defer h.lock()()
	s, o, ok := h.operationState(w)
	if !ok {
		return
	}
	if in.Revision != o.Revision {
		fail(w, 409, conflict.Error())
		return
	}
	entry := in.Entry
	entry.Room = strings.TrimSpace(entry.Room)
	entry.AcademicYear = s.Academics.ActiveYear
	if e := validRoutine(s, entry); e != nil {
		fail(w, 400, e.Error())
		return
	}
	idx := -1
	for i, old := range o.Routine {
		if entry.ID != "" && old.ID == entry.ID {
			idx = i
			continue
		}
		if old.Weekday == entry.Weekday && old.Period == entry.Period && old.AcademicYear == entry.AcademicYear {
			if old.ClassName == entry.ClassName && old.Section == entry.Section {
				fail(w, 409, "This section already has a class in that slot")
				return
			}
			if old.TeacherID == entry.TeacherID {
				fail(w, 409, "Teacher already has a class in this slot")
				return
			}
			if entry.Room != "" && strings.EqualFold(old.Room, entry.Room) {
				fail(w, 409, "Room already booked in this slot")
				return
			}
		}
	}
	if entry.ID == "" {
		b := make([]byte, 16)
		if _, e := rand.Read(b); e != nil {
			fail(w, 500, "Could not generate period ID")
			return
		}
		entry.ID = "RT-" + hex.EncodeToString(b)
		o.Routine = append(o.Routine, entry)
	} else if idx < 0 {
		fail(w, 404, "Period not found")
		return
	} else {
		o.Routine[idx] = entry
	}
	h.commitOperations(w, s, o, u)
}
func (h HTTP) DeleteRoutine(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	if u.Role != "admin" {
		fail(w, 403, "Only administrators can edit the routine")
		return
	}
	var in deleteRequest
	if !decodeBody(w, r, &in) {
		return
	}
	defer h.lock()()
	s, o, ok := h.operationState(w)
	if !ok {
		return
	}
	if in.Revision != o.Revision {
		fail(w, 409, conflict.Error())
		return
	}
	for i, entry := range o.Routine {
		if entry.ID == in.ID {
			o.Routine = append(o.Routine[:i], o.Routine[i+1:]...)
			h.commitOperations(w, s, o, u)
			return
		}
	}
	fail(w, 404, "Period not found")
}

// Directory writes and operations writes share a mutex. Protect historical attendance
// and reject directory changes that would orphan an existing timetable entry.
func (h HTTP) checkOperationReferences(next Snapshot) error {
	if h.Mutex == nil {
		return nil
	}
	o, e := h.readOperations()
	if e != nil {
		return e
	}
	for _, a := range o.Attendance {
		if _, ok := studentByID(next, a.StudentID); !ok {
			return fmt.Errorf("Student %s has attendance history; mark inactive instead of deleting", a.StudentID)
		}
	}
	for _, r := range o.Routine {
		if validRoutine(next, r) != nil {
			return fmt.Errorf("Routine period %s depends on these records; remove or edit the scheduled period first", r.ID)
		}
	}
	return nil
}
