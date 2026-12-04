package school

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"example.com/school-management/backend/internal/auth"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const AssessmentCollection = "exams_results_notices"

type ExamStudent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Roll string `json:"roll"`
}
type Exam struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	ClassName    string        `json:"className"`
	Section      string        `json:"section"`
	AcademicYear string        `json:"academicYear"`
	CreatedAt    string        `json:"createdAt"`
	Published    bool          `json:"published"`
	Roster       []ExamStudent `json:"roster"`
	Subjects     []Subject     `json:"subjects"`
}
type Notice struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Audience  string `json:"audience"`
	Body      string `json:"body"`
	Published bool   `json:"published"`
	Pinned    bool   `json:"pinned"`
	CreatedAt string `json:"createdAt"`
}
type Assessment struct {
	Revision int               `json:"revision"`
	Exams    []Exam            `json:"exams"`
	Marks    map[string]string `json:"marks"`
	Notices  []Notice          `json:"notices"`
}
type Result struct {
	Total  int     `json:"total"`
	GPA    float64 `json:"gpa"`
	Letter string  `json:"letter"`
}
type assessmentResponse struct {
	Assessment
	Results map[string]Result `json:"results"`
}
type assessmentRequest struct {
	Revision  int               `json:"revision"`
	Action    string            `json:"action"`
	ID        string            `json:"id,omitempty"`
	Exam      *Exam             `json:"exam,omitempty"`
	Notice    *Notice           `json:"notice,omitempty"`
	Published bool              `json:"published,omitempty"`
	Updates   map[string]string `json:"updates,omitempty"`
}

func blankAssessment() Assessment {
	return Assessment{Exams: []Exam{}, Marks: map[string]string{}, Notices: []Notice{}}
}
func decodeAssessment(raw []byte) (Assessment, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
		return blankAssessment(), nil
	}
	var a Assessment
	err := json.Unmarshal(raw, &a)
	if err == nil && (a.Exams == nil || a.Marks == nil || a.Notices == nil || a.Revision < 0) {
		err = errors.New("invalid assessment snapshot")
	}
	return a, err
}
func (h HTTP) readAssessment() (Assessment, error) {
	if e := h.Store.EnsureCollection(AssessmentCollection); e != nil {
		return Assessment{}, e
	}
	var raw json.RawMessage
	if e := h.Store.Read(AssessmentCollection, &raw); e != nil {
		return Assessment{}, e
	}
	return decodeAssessment(raw)
}
func examHasStudent(e Exam, id string) bool {
	for _, s := range e.Roster {
		if s.ID == id {
			return true
		}
	}
	return false
}
func examHasSubject(e Exam, id string) bool {
	for _, s := range e.Subjects {
		if s.ID == id {
			return true
		}
	}
	return false
}
func gradePoint(n int) float64 {
	switch {
	case n >= 80:
		return 5
	case n >= 70:
		return 4
	case n >= 60:
		return 3.5
	case n >= 50:
		return 3
	case n >= 40:
		return 2
	case n >= 33:
		return 1
	}
	return 0
}
func resultFor(e Exam, marks map[string]string, id string) (Result, bool) {
	if len(e.Subjects) == 0 {
		return Result{}, false
	}
	total := 0
	points := 0.0
	failed := false
	for _, sub := range e.Subjects {
		n, err := strconv.Atoi(marks[e.ID+"|"+id+"|"+sub.ID])
		if err != nil || n < 0 || n > 100 {
			return Result{}, false
		}
		total += n
		p := gradePoint(n)
		points += p
		failed = failed || p == 0
	}
	g := points / float64(len(e.Subjects))
	letter := "D"
	switch {
	case failed:
		g = 0
		letter = "F"
	case g >= 5:
		letter = "A+"
	case g >= 4:
		letter = "A"
	case g >= 3.5:
		letter = "A-"
	case g >= 3:
		letter = "B"
	case g >= 2:
		letter = "C"
	}
	return Result{Total: total, GPA: g, Letter: letter}, true
}
func scopeAssessment(a Assessment, s Snapshot, u auth.User) assessmentResponse {
	out := blankAssessment()
	out.Revision = a.Revision
	results := map[string]Result{}
	if u.Role == "admin" {
		out = a
		for _, e := range a.Exams {
			for _, st := range e.Roster {
				if r, ok := resultFor(e, a.Marks, st.ID); ok {
					results[e.ID+"|"+st.ID] = r
				}
			}
		}
		return assessmentResponse{out, results}
	}
	pid := s.Links[u.ID]
	t, tok := teacherByID(s, pid)
	st, sok := studentByID(s, pid)
	for _, n := range a.Notices {
		if n.Published && (n.Audience == "All" || u.Role == "teacher" && n.Audience == "Teachers" || u.Role == "student" && n.Audience == "Students") {
			out.Notices = append(out.Notices, n)
		}
	}
	for _, e := range a.Exams {
		copyExam := e
		copyExam.Roster = []ExamStudent{}
		copyExam.Subjects = []Subject{}
		if u.Role == "student" && sok && st.Status == "Active" && e.Published && examHasStudent(e, pid) {
			for _, r := range e.Roster {
				if r.ID == pid {
					copyExam.Roster = append(copyExam.Roster, r)
				}
			}
			copyExam.Subjects = e.Subjects
			if r, ok := resultFor(e, a.Marks, pid); ok {
				results[e.ID+"|"+pid] = r
			}
		} else if u.Role == "teacher" && tok && e.AcademicYear == s.Academics.ActiveYear {
			for _, sub := range e.Subjects {
				if assigned(t, e.ClassName, e.Section, sub.ID) {
					copyExam.Subjects = append(copyExam.Subjects, sub)
				}
			}
			if len(copyExam.Subjects) == 0 {
				continue
			}
			for _, r := range e.Roster {
				if live, ok := studentByID(s, r.ID); ok && live.Status == "Active" && live.ClassName == e.ClassName && live.Section == e.Section && live.AcademicYear == e.AcademicYear {
					copyExam.Roster = append(copyExam.Roster, r)
				}
			}
		} else {
			continue
		}
		out.Exams = append(out.Exams, copyExam)
		for _, r := range copyExam.Roster {
			for _, sub := range copyExam.Subjects {
				k := e.ID + "|" + r.ID + "|" + sub.ID
				if v, ok := a.Marks[k]; ok {
					out.Marks[k] = v
				}
			}
		}
	}
	return assessmentResponse{out, results}
}
func (h HTTP) GetAssessment(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	defer h.lock()()
	s, e := h.read()
	if e != nil {
		fail(w, 500, "Could not read school records")
		return
	}
	a, e := h.readAssessment()
	if e != nil {
		fail(w, 500, "Could not read assessments")
		return
	}
	send(w, 200, scopeAssessment(a, s, u))
}
func assessmentID(prefix string) (string, error) {
	b := make([]byte, 12)
	_, e := rand.Read(b)
	return prefix + hex.EncodeToString(b), e
}
func (h HTTP) SaveAssessment(w http.ResponseWriter, r *http.Request) {
	u, ok := h.operationUser(w, r)
	if !ok {
		return
	}
	var q assessmentRequest
	if !decodeBody(w, r, &q) {
		return
	}
	if u.Role != "admin" && (u.Role != "teacher" || q.Action != "marks") {
		fail(w, 403, "Not permitted")
		return
	}
	defer h.lock()()
	s, e := h.read()
	if e != nil {
		fail(w, 500, "Could not read school records")
		return
	}
	a, e := h.readAssessment()
	if e != nil {
		fail(w, 500, "Could not read assessments")
		return
	}
	if q.Revision != a.Revision {
		fail(w, 409, "Records changed. Refresh before saving again.")
		return
	}
	ei := -1
	for i, x := range a.Exams {
		if x.ID == q.ID {
			ei = i
			break
		}
	}
	ni := -1
	for i, x := range a.Notices {
		if x.ID == q.ID {
			ni = i
			break
		}
	}
	switch q.Action {
	case "createExam":
		if q.Exam == nil {
			fail(w, 400, "Exam required")
			return
		}
		x := *q.Exam
		x.Name = strings.TrimSpace(x.Name)
		if len([]rune(x.Name)) < 2 || len([]rune(x.Name)) > 75 || !sectionExists(s, x.ClassName, x.Section) || x.AcademicYear != s.Academics.ActiveYear {
			fail(w, 400, "Invalid exam name, section or academic year")
			return
		}
		for _, old := range a.Exams {
			if strings.EqualFold(old.Name, x.Name) && old.ClassName == x.ClassName && old.Section == x.Section && old.AcademicYear == x.AcademicYear {
				fail(w, 409, "Exam already exists")
				return
			}
		}
		x.Roster = []ExamStudent{}
		x.Subjects = []Subject{}
		for _, st := range s.Students {
			if st.Status == "Active" && st.ClassName == x.ClassName && st.Section == x.Section && st.AcademicYear == x.AcademicYear {
				x.Roster = append(x.Roster, ExamStudent{st.ID, st.Name, st.Roll})
			}
		}
		for _, sub := range s.Academics.Subjects {
			if has(s.Academics.ClassSubjects[x.ClassName], sub.ID) {
				x.Subjects = append(x.Subjects, sub)
			}
		}
		if len(x.Roster) == 0 || len(x.Subjects) == 0 {
			fail(w, 400, "Add active students and map subjects before creating an exam")
			return
		}
		x.ID, e = assessmentID("EX-")
		if e != nil {
			fail(w, 500, "Could not generate ID")
			return
		}
		x.Published = false
		x.CreatedAt = time.Now().In(time.FixedZone("BD", 21600)).Format("2006-01-02")
		a.Exams = append([]Exam{x}, a.Exams...)
	case "marks":
		if ei < 0 {
			fail(w, 404, "Exam not found")
			return
		}
		x := a.Exams[ei]
		if x.Published {
			fail(w, 409, "Published marks are locked")
			return
		}
		if len(q.Updates) == 0 {
			fail(w, 400, "No marks supplied")
			return
		}
		t, tok := teacherByID(s, s.Links[u.ID])
		for key, v := range q.Updates {
			p := strings.Split(key, "|")
			if len(p) != 2 || !examHasStudent(x, p[0]) || !examHasSubject(x, p[1]) {
				fail(w, 400, "Invalid student or subject for exam")
				return
			}
			if u.Role == "teacher" {
				st, ok := studentByID(s, p[0])
				if !tok || !ok || st.Status != "Active" || st.ClassName != x.ClassName || st.Section != x.Section || st.AcademicYear != x.AcademicYear || x.AcademicYear != s.Academics.ActiveYear || !assigned(t, x.ClassName, x.Section, p[1]) {
					fail(w, 403, "Marks outside your assigned roster or subject")
					return
				}
			}
			if v != "" {
				n, err := strconv.Atoi(v)
				if err != nil || n < 0 || n > 100 || strconv.Itoa(n) != v {
					fail(w, 400, "Marks must be whole numbers from 0 to 100")
					return
				}
			}
		}
		for k, v := range q.Updates {
			key := x.ID + "|" + k
			if v == "" {
				delete(a.Marks, key)
			} else {
				a.Marks[key] = v
			}
		}
	case "publishExam":
		if ei < 0 {
			fail(w, 404, "Exam not found")
			return
		}
		x := a.Exams[ei]
		if q.Published {
			for _, st := range x.Roster {
				if _, ok := resultFor(x, a.Marks, st.ID); !ok {
					fail(w, 409, "Complete all exam marks before publishing")
					return
				}
			}
		}
		a.Exams[ei].Published = q.Published
	case "deleteExam":
		if ei < 0 {
			fail(w, 404, "Exam not found")
			return
		}
		if a.Exams[ei].Published {
			fail(w, 409, "Unpublish this exam before deleting")
			return
		}
		a.Exams = append(a.Exams[:ei], a.Exams[ei+1:]...)
		for k := range a.Marks {
			if strings.HasPrefix(k, q.ID+"|") {
				delete(a.Marks, k)
			}
		}
	case "saveNotice":
		if q.Notice == nil {
			fail(w, 400, "Notice required")
			return
		}
		n := *q.Notice
		n.Title = strings.TrimSpace(n.Title)
		n.Body = strings.TrimSpace(n.Body)
		if len([]rune(n.Title)) < 4 || len([]rune(n.Title)) > 100 || len([]rune(n.Body)) < 10 || len([]rune(n.Body)) > 5000 || !has([]string{"General", "Examination", "Event", "Staff"}, n.Category) || !has([]string{"All", "Teachers", "Students"}, n.Audience) {
			fail(w, 400, "Invalid notice content, category or audience")
			return
		}
		if n.ID == "" {
			n.ID, e = assessmentID("NT-")
			if e != nil {
				fail(w, 500, "Could not generate ID")
				return
			}
			n.CreatedAt = time.Now().In(time.FixedZone("BD", 21600)).Format("2006-01-02")
			a.Notices = append([]Notice{n}, a.Notices...)
		} else {
			if ni < 0 || q.ID != n.ID {
				fail(w, 404, "Notice not found")
				return
			}
			n.CreatedAt = a.Notices[ni].CreatedAt
			a.Notices[ni] = n
		}
	case "deleteNotice":
		if ni < 0 {
			fail(w, 404, "Notice not found")
			return
		}
		a.Notices = append(a.Notices[:ni], a.Notices[ni+1:]...)
	default:
		fail(w, 400, "Invalid assessment action")
		return
	}
	a.Revision++
	e = h.Store.Update(AssessmentCollection, func(raw []byte) (any, error) {
		old, err := decodeAssessment(raw)
		if err != nil {
			return nil, err
		}
		if old.Revision != q.Revision {
			return nil, conflict
		}
		return a, nil
	})
	if e != nil {
		if errors.Is(e, conflict) {
			fail(w, 409, "Records changed. Refresh before saving again.")
		} else {
			fail(w, 500, "Could not save assessments")
		}
		return
	}
	send(w, 200, scopeAssessment(a, s, u))
}
func (h HTTP) checkAssessmentReferences(next Snapshot) error {
	a, e := h.readAssessment()
	if e != nil {
		return e
	}
	for _, exam := range a.Exams {
		for _, st := range exam.Roster {
			if _, ok := studentByID(next, st.ID); !ok {
				return fmt.Errorf("Student %s has examination history; mark inactive instead of deleting", st.ID)
			}
		}
	}
	return nil
}
