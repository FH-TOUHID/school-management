package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const SessionCookie = "edusphere_session"
const SessionTTL = 12 * time.Hour

type HTTP struct {
	AuthoritySetupKey string
	SessionCookieName string
	authorityMu       sync.Mutex
	Auth              *Service
	SecureCookies     bool
	mu                sync.Mutex
	failures          map[string]failure
}
type failure struct {
	Attempts int
	Since    time.Time
}

func NewHTTP(s *Service, secureCookies bool) *HTTP {
	return &HTTP{Auth: s, SecureCookies: secureCookies, failures: make(map[string]failure)}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON request")
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Only one JSON object is allowed")
		return false
	}
	return true
}
func (a *HTTP) cookieName() string {
	if a.SessionCookieName != "" {
		return a.SessionCookieName
	}
	return SessionCookie
}
func (a *HTTP) setCookie(w http.ResponseWriter, token string, ttl time.Duration) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(), Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: a.SecureCookies, MaxAge: int(ttl.Seconds())})
}
func (a *HTTP) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(), Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: a.SecureCookies, MaxAge: -1})
}
func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
func (a *HTTP) limited(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	entry := a.failures[ip]
	if time.Since(entry.Since) > 10*time.Minute {
		delete(a.failures, ip)
		return false
	}
	return entry.Attempts >= 5
}
func (a *HTTP) markFailure(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	current := a.failures[ip]
	if current.Since.IsZero() || time.Since(current.Since) > 10*time.Minute {
		current = failure{Since: time.Now()}
	}
	current.Attempts++
	a.failures[ip] = current
}
func (a *HTTP) clearFailures(ip string) { a.mu.Lock(); delete(a.failures, ip); a.mu.Unlock() }

func (a *HTTP) Login(w http.ResponseWriter, r *http.Request) {
	ip := remoteIP(r)
	if a.limited(ip) {
		writeError(w, http.StatusTooManyRequests, "Too many attempts. Try again later.")
		return
	}
	var payload struct {
		LoginID  string `json:"loginId"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &payload) {
		return
	}
	if len(payload.LoginID) > 100 || len(payload.Password) > 128 || payload.LoginID == "" || payload.Password == "" {
		writeError(w, http.StatusBadRequest, "Login ID and password are required")
		return
	}
	user, token, err := a.Auth.Login(payload.LoginID, payload.Password, SessionTTL)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			a.markFailure(ip)
			writeError(w, http.StatusUnauthorized, "Invalid login ID or password")
			return
		}
		log.Printf("login storage: %v", err)
		writeError(w, http.StatusInternalServerError, "Login unavailable")
		return
	}
	a.clearFailures(ip)
	a.setCookie(w, token, SessionTTL)
	writeJSON(w, http.StatusOK, map[string]any{"user": user})
}

// currentUser authenticates the session cookie; it never accepts a user ID from the client.
func (a *HTTP) currentUser(r *http.Request) (User, error) {
	cookie, err := r.Cookie(a.cookieName())
	if err != nil {
		return User{}, ErrInvalidCredentials
	}
	return a.Auth.AuthenticateSession(cookie.Value)
}
func (a *HTTP) RequireRoles(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user, err := a.currentUser(r)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "Please log in")
				return
			}
			if user.MustChangePassword {
				writeError(w, http.StatusForbidden, "Password change required")
				return
			}
			for _, role := range roles {
				if user.Role == role {
					next(w, r)
					return
				}
			}
			writeError(w, http.StatusForbidden, "You do not have permission")
		}
	}
}
func (a *HTTP) Me(w http.ResponseWriter, r *http.Request) {
	user, err := a.currentUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Please log in")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": user.Public()})
}
func (a *HTTP) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(a.cookieName()); err == nil {
		if err := a.Auth.RevokeSession(cookie.Value); err != nil {
			log.Printf("logout storage: %v", err)
			writeError(w, 500, "Logout failed")
			return
		}
	}
	a.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
}
func (a *HTTP) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, err := a.currentUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Please log in")
		return
	}
	var payload struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if !readJSON(w, r, &payload) {
		return
	}
	if err := ValidateNewPassword(payload.NewPassword); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if err := a.Auth.ChangePassword(user, payload.CurrentPassword, payload.NewPassword); err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			writeError(w, 401, "Current password is incorrect")
			return
		}
		if errors.Is(err, ErrNoAccount) {
			writeError(w, 404, "Account not found")
			return
		}
		if err.Error() == "new password must be different" {
			writeError(w, 400, err.Error())
			return
		}
		log.Printf("change password storage: %v", err)
		writeError(w, 500, "Could not update password")
		return
	}
	// authVersion increments, so ALL old sessions are invalidated by validation.
	a.clearCookie(w)
	writeJSON(w, 200, map[string]string{"message": "Password changed. Please log in again."})
}
func (a *HTTP) CreateAccount(w http.ResponseWriter, r *http.Request) {
	a.Auth.loginMu.Lock()
	defer a.Auth.loginMu.Unlock()
	actor, authErr := a.currentUser(r)
	if authErr != nil {
		writeError(w, 401, "Please log in")
		return
	}
	if actor.Role != "admin" || actor.MustChangePassword {
		writeError(w, 403, "You do not have permission")
		return
	}
	var p struct {
		Name     string `json:"name"`
		LoginID  string `json:"loginId"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &p) {
		return
	}
	user, err := a.Auth.CreateStaffOrStudent(p.Name, p.LoginID, p.Role, p.Password)
	if err != nil {
		if errors.Is(err, ErrLoginExists) {
			writeError(w, 409, "Login ID already exists")
			return
		}
		if strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "password") || strings.Contains(err.Error(), "only create") {
			writeError(w, 400, err.Error())
			return
		}
		log.Printf("create account storage: %v", err)
		writeError(w, 500, "Could not create account")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}
func (a *HTTP) ListAccounts(w http.ResponseWriter, r *http.Request) {
	users, err := a.Auth.ListUsers()
	if err != nil {
		log.Printf("list users: %v", err)
		writeError(w, 500, "Could not list accounts")
		return
	}
	visible := make([]PublicUser, 0, len(users))
	for _, u := range users {
		if u.Role != AuthorityRole {
			visible = append(visible, u)
		}
	}
	writeJSON(w, 200, map[string]any{"users": visible})
}
