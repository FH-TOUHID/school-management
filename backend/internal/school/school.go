// Package school owns the CP3 academic directory. One snapshot keeps transfers atomic.
package school

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"example.com/school-management/backend/internal/auth"
	"example.com/school-management/backend/internal/storage"
)

const Collection = "school_records"

type Class struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Sections []string `json:"sections"`
}
type Subject struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Code     string `json:"code"`
	Category string `json:"category"`
}
type Academic struct {
	ActiveYear    string              `json:"activeYear"`
	Years         []string            `json:"years"`
	Classes       []Class             `json:"classes"`
	Subjects      []Subject           `json:"subjects"`
	ClassSubjects map[string][]string `json:"classSubjects"`
}
type Student struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Gender        string `json:"gender"`
	DateOfBirth   string `json:"dateOfBirth"`
	AdmissionDate string `json:"admissionDate"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	Status        string `json:"status"`
	ClassName     string `json:"className"`
	Section       string `json:"section"`
	Roll          string `json:"roll"`
	AcademicYear  string `json:"academicYear"`
}
type Assignment struct {
	ClassName string `json:"className"`
	Section   string `json:"section"`
	SubjectID string `json:"subjectId"`
}
type Teacher struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Gender        string       `json:"gender"`
	Email         string       `json:"email"`
	Phone         string       `json:"phone"`
	Status        string       `json:"status"`
	Designation   string       `json:"designation"`
	Qualification string       `json:"qualification"`
	JoiningDate   string       `json:"joiningDate"`
	Assignments   []Assignment `json:"assignments"`
}
type Snapshot struct {
	Revision  int               `json:"revision"`
	Academics Academic          `json:"academics"`
	Students  []Student         `json:"students"`
	Teachers  []Teacher         `json:"teachers"`
	Links     map[string]string `json:"links"`
}

func blank() Snapshot {
	y := strconv.Itoa(time.Now().Year())
	return Snapshot{Academics: Academic{ActiveYear: y, Years: []string{y}, Classes: []Class{}, Subjects: []Subject{}, ClassSubjects: map[string][]string{}}, Students: []Student{}, Teachers: []Teacher{}, Links: map[string]string{}}
}
func decode(raw []byte) (Snapshot, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
		return blank(), nil
	}
	var s Snapshot
	err := json.Unmarshal(raw, &s)
	if err == nil && (s.Academics.ClassSubjects == nil || s.Links == nil || s.Students == nil || s.Teachers == nil || s.Academics.Classes == nil || s.Academics.Subjects == nil) {
		err = errors.New("invalid school snapshot")
	}
	return s, err
}
func has(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
func match(pattern, s string) bool { return regexp.MustCompile(pattern).MatchString(s) }
func validID(s string) bool        { return match(`^[A-Za-z0-9_-]{1,80}$`, s) }
func nameOK(s string) bool         { return len([]rune(strings.TrimSpace(s))) >= 2 && len([]rune(s)) <= 100 }
func dateOK(s string, optional bool) bool {
	if optional && s == "" {
		return true
	}
	_, e := time.Parse("2006-01-02", s)
	return e == nil
}
func contactOK(email, phone string) bool {
	return (email == "" || len(email) <= 254 && match(`^[^\s@]+@[^\s@]+\.[^\s@]+$`, email)) && (phone == "" || match(`^\+?[0-9 -]{7,17}$`, phone))
}
func validate(s Snapshot, accounts []auth.PublicUser) error {
	a := s.Academics
	if a.Classes == nil || a.Subjects == nil || a.ClassSubjects == nil || s.Students == nil || s.Teachers == nil || s.Links == nil {
		return errors.New("Missing directory collections")
	}
	if !has(a.Years, a.ActiveYear) {
		return errors.New("Select a valid active academic year")
	}
	years := map[string]bool{}
	for _, y := range a.Years {
		if !match(`^[0-9]{4}$`, y) || years[y] {
			return errors.New("Invalid or duplicate academic year")
		}
		years[y] = true
	}
	classes := map[string]Class{}
	classNames := map[string]bool{}
	ids := map[string]bool{}
	for _, c := range a.Classes {
		key := strings.ToLower(c.Name)
		if !validID(c.ID) || ids[c.ID] || classNames[key] || !match(`^[A-Za-z0-9 -]{1,20}$`, c.Name) || strings.TrimSpace(c.Name) != c.Name || len(c.Sections) == 0 {
			return errors.New("Invalid or duplicate class; at least one section required")
		}
		ids[c.ID] = true
		classNames[key] = true
		classes[c.Name] = c
		seen := map[string]bool{}
		for _, sec := range c.Sections {
			if !match(`^[A-Z0-9]{1,3}$`, sec) || seen[sec] {
				return errors.New("Invalid or duplicate section")
			}
			seen[sec] = true
		}
	}
	subjects := map[string]bool{}
	codes := map[string]bool{}
	names := map[string]bool{}
	for _, sub := range a.Subjects {
		n := strings.ToLower(sub.Name)
		if !validID(sub.ID) || subjects[sub.ID] || !nameOK(sub.Name) || names[n] || !match(`^[A-Z0-9-]{2,12}$`, sub.Code) || codes[sub.Code] || !has([]string{"Core", "Science", "Arts", "Commerce", "Optional"}, sub.Category) {
			return errors.New("Invalid or duplicate subject")
		}
		subjects[sub.ID] = true
		codes[sub.Code] = true
		names[n] = true
	}
	for c, ss := range a.ClassSubjects {
		if _, ok := classes[c]; !ok {
			return errors.New("Subject mapping refers to unknown class")
		}
		seen := map[string]bool{}
		for _, id := range ss {
			if !subjects[id] || seen[id] {
				return errors.New("Invalid or duplicate subject mapping")
			}
			seen[id] = true
		}
	}
	rolls := map[string]bool{}
	profiles := map[string]string{}
	for _, st := range s.Students {
		r, e := strconv.Atoi(st.Roll)
		key := st.AcademicYear + "|" + st.ClassName + "|" + st.Section + "|" + strconv.Itoa(r)
		if !validID(st.ID) || profiles[st.ID] != "" || !nameOK(st.Name) || !contactOK(st.Email, st.Phone) || !dateOK(st.DateOfBirth, true) || !dateOK(st.AdmissionDate, false) || !years[st.AcademicYear] || !has(classes[st.ClassName].Sections, st.Section) || !has([]string{"Active", "Inactive"}, st.Status) || e != nil || r < 1 || r > 999 || rolls[key] {
			return fmt.Errorf("Invalid student or duplicate roll: %s", st.Name)
		}
		rolls[key] = true
		profiles[st.ID] = "student"
	}
	emails := map[string]bool{}
	for _, t := range s.Teachers {
		email := strings.ToLower(t.Email)
		if !validID(t.ID) || profiles[t.ID] != "" || !nameOK(t.Name) || !contactOK(t.Email, t.Phone) || !dateOK(t.JoiningDate, false) || !has([]string{"Active", "Inactive", "On leave"}, t.Status) || t.Assignments == nil || len(t.Designation) > 100 || len(t.Qualification) > 200 || (email != "" && emails[email]) {
			return fmt.Errorf("Invalid teacher: %s", t.Name)
		}
		profiles[t.ID] = "teacher"
		emails[email] = true
		seen := map[Assignment]bool{}
		for _, as := range t.Assignments {
			if !has(classes[as.ClassName].Sections, as.Section) || !has(a.ClassSubjects[as.ClassName], as.SubjectID) || seen[as] {
				return fmt.Errorf("Invalid teaching assignment: %s", t.Name)
			}
			seen[as] = true
		}
	}
	roles := map[string]string{}
	for _, u := range accounts {
		roles[u.ID] = u.Role
	}
	linked := map[string]bool{}
	for uid, pid := range s.Links {
		if roles[uid] == "" || roles[uid] != profiles[pid] || roles[uid] == "admin" || linked[pid] {
			return errors.New("Account link invalid, duplicate or profile is still linked; unlink it first")
		}
		linked[pid] = true
	}
	return nil
}

var conflict = errors.New("Records changed in another request. Reload before saving again.")
var yearConflict = errors.New("Cannot switch academic year with existing student records; promotion/history is not implemented yet")

type HTTP struct {
	Store             *storage.Store
	Auth              *auth.Service
	Mutex             *sync.Mutex
	SessionCookieName string
}

func (h HTTP) read() (Snapshot, error) {
	var raw json.RawMessage
	if err := h.Store.Read(Collection, &raw); err != nil {
		return Snapshot{}, err
	}
	return decode(raw)
}
func (h HTTP) save(next Snapshot) (Snapshot, error) {
	accounts, err := h.Auth.ListUsers()
	if err != nil {
		return Snapshot{}, err
	}
	if err = validate(next, accounts); err != nil {
		return Snapshot{}, err
	}
	err = h.Store.Update(Collection, func(raw []byte) (any, error) {
		old, e := decode(raw)
		if e != nil {
			return nil, e
		}
		if old.Revision != next.Revision {
			return nil, conflict
		}
		if len(old.Students) > 0 && old.Academics.ActiveYear != next.Academics.ActiveYear {
			return nil, yearConflict
		}
		next.Revision++
		return next, nil
	})
	return next, err
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	send(w, status, map[string]string{"error": msg})
}
func (h HTTP) cookieName() string {
	if h.SessionCookieName != "" {
		return h.SessionCookieName
	}
	return auth.SessionCookie
}
func (h HTTP) Get(w http.ResponseWriter, r *http.Request) {
	c, e := r.Cookie(h.cookieName())
	if e != nil {
		fail(w, 401, "Please log in")
		return
	}
	u, e := h.Auth.AuthenticateSession(c.Value)
	if e != nil {
		fail(w, 401, "Please log in")
		return
	}
	s, e := h.read()
	if e != nil {
		fail(w, 500, "Could not read school records")
		return
	}
	send(w, 200, scope(s, u.ID, u.Role))
}
func scope(s Snapshot, uid, role string) Snapshot {
	if role == "admin" {
		return s
	}
	pid := s.Links[uid]
	s.Links = map[string]string{}
	if pid != "" {
		s.Links[uid] = pid
	}
	students := []Student{}
	teachers := []Teacher{}
	if role == "student" {
		for _, st := range s.Students {
			if st.ID == pid && st.Status == "Active" {
				students = append(students, st)
			}
		}
	} else if role == "teacher" {
		for _, t := range s.Teachers {
			if t.ID == pid && t.Status == "Active" {
				teachers = append(teachers, t)
				for _, st := range s.Students {
					for _, a := range t.Assignments {
						if st.ClassName == a.ClassName && st.Section == a.Section && st.Status == "Active" {
							st.Email = ""
							st.Phone = ""
							st.DateOfBirth = ""
							students = append(students, st)
							break
						}
					}
				}
			}
		}
	}
	s.Students = students
	s.Teachers = teachers
	return s
}
func (h HTTP) Put(w http.ResponseWriter, r *http.Request) {
	defer h.lock()()
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		fail(w, 415, "JSON required")
		return
	}
	var s Snapshot
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
	d.DisallowUnknownFields()
	if e := d.Decode(&s); e != nil {
		fail(w, 400, "Invalid school records JSON")
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		fail(w, 400, "Only one JSON object allowed")
		return
	}
	accounts, e := h.Auth.ListUsers()
	if e != nil {
		fail(w, 500, "Could not read accounts")
		return
	}
	if e = validate(s, accounts); e != nil {
		fail(w, 400, e.Error())
		return
	}
	if e = h.checkOperationReferences(s); e != nil {
		fail(w, 409, e.Error())
		return
	}
	if e = h.checkAssessmentReferences(s); e != nil {
		fail(w, 409, e.Error())
		return
	}
	next, e := h.save(s)
	if errors.Is(e, conflict) || errors.Is(e, yearConflict) {
		fail(w, 409, e.Error())
		return
	}
	if e != nil {
		fail(w, 500, "Could not save school records")
		return
	}
	send(w, 200, next)
}
