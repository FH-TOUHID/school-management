package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/school-management/backend/internal/storage"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrLoginExists = errors.New("login ID already exists")
var ErrNoAccount = errors.New("account not found")

type User struct {
	RecoveryHash string `json:"recoveryHash,omitempty"`
	AuthorityAudit []AuthorityEvent `json:"authorityAudit,omitempty"`
	SchoolName string `json:"schoolName,omitempty"`
	Designation string `json:"designation,omitempty"`
	ID                 string    `json:"id"`
	LoginID            string    `json:"loginId"`
	Name               string    `json:"name"`
	Role               string    `json:"role"`
	PasswordHash       string    `json:"passwordHash"`
	MustChangePassword bool      `json:"mustChangePassword"`
	AuthVersion        int       `json:"authVersion"`
	CreatedAt          time.Time `json:"createdAt"`
}

type PublicUser struct {
	ID                 string `json:"id"`
	LoginID            string `json:"loginId"`
	Name               string `json:"name"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"mustChangePassword"`
}

func (u User) Public() PublicUser {
	return PublicUser{u.ID, u.LoginID, u.Name, u.Role, u.MustChangePassword}
}

type Session struct {
	TokenHash   string    `json:"tokenHash"`
	UserID      string    `json:"userId"`
	AuthVersion int       `json:"authVersion"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type Service struct {
	Store *storage.Store
	loginMu sync.Mutex
}

func NewService(store *storage.Store) (*Service, error) {
	if err := store.EnsureCollection("users"); err != nil {
		return nil, err
	}
	if err := store.EnsureCollection("sessions"); err != nil {
		return nil, err
	}
	return &Service{Store: store}, nil
}

func normalizeLoginID(loginID string) string { return strings.ToLower(strings.TrimSpace(loginID)) }
func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func validRole(role string) bool { return role == "admin" || role == "teacher" || role == "student" }

func (s *Service) createUser(name, loginID, role, password string, initialAdmin bool) (PublicUser, error) {
	loginID = normalizeLoginID(loginID)
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 || len(loginID) < 3 || len(loginID) > 100 || strings.ContainsAny(loginID, " \t\r\n") || !validRole(role) {
		return PublicUser{}, errors.New("invalid name, login ID, or role")
	}
	if err := ValidateNewPassword(password); err != nil {
		return PublicUser{}, err
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return PublicUser{}, err
	}
	id, err := randomHex(16)
	if err != nil {
		return PublicUser{}, err
	}
	user := User{ID: id, Name: name, LoginID: loginID, Role: role, PasswordHash: passwordHash,
		MustChangePassword: !initialAdmin, AuthVersion: 1, CreatedAt: time.Now().UTC()}
	err = s.Store.Update("users", func(existing []byte) (any, error) {
		var all []User
		if err := json.Unmarshal(existing, &all); err != nil {
			return nil, err
		}
		if initialAdmin {
			if hasAuthority(all) { return nil, ErrAuthorityDenied }
			for _, u := range all {
				if u.Role == "admin" {
					return nil, errors.New("admin already exists")
				}
			}
		}
		for _, u := range all {
			if normalizeLoginID(u.LoginID) == loginID {
				return nil, ErrLoginExists
			}
		}
		all = append(all, user)
		return all, nil
	})
	if err != nil {
		return PublicUser{}, err
	}
	return user.Public(), nil
}

func (s *Service) CreateInitialAdmin(name, loginID, password string) (PublicUser, error) {
	return s.createUser(name, loginID, "admin", password, true)
}
func (s *Service) CreateStaffOrStudent(name, loginID, role, password string) (PublicUser, error) {
	if role != "teacher" && role != "student" {
		return PublicUser{}, errors.New("admin can only create teacher or student accounts")
	}
	return s.createUser(name, loginID, role, password, false)
}

func (s *Service) allUsers() ([]User, error) {
	var users []User
	return users, s.Store.Read("users", &users)
}
func (s *Service) ListUsers() ([]PublicUser, error) {
	users, err := s.allUsers()
	if err != nil {
		return nil, err
	}
	out := make([]PublicUser, 0, len(users))
	for _, u := range users {
		out = append(out, u.Public())
	}
	return out, nil
}
func (s *Service) getByID(id string) (User, error) {
	users, err := s.allUsers()
	if err != nil {
		return User{}, err
	}
	for _, u := range users {
		if u.ID == id {
			return u, nil
		}
	}
	return User{}, ErrNoAccount
}
func (s *Service) authenticate(loginID, password string) (User, error) {
	users, err := s.allUsers()
	if err != nil {
		return User{}, err
	}
	for _, u := range users {
		if normalizeLoginID(u.LoginID) == normalizeLoginID(loginID) && VerifyPassword(u.PasswordHash, password) {
			return u, nil
		}
	}
	return User{}, ErrInvalidCredentials
}

// CreateSession stores only a SHA-256 hash of the random session token.
func (s *Service) CreateSession(u User, ttl time.Duration) (string, error) {
	raw, err := randomHex(32)
	if err != nil {
		return "", err
	}
	entry := Session{TokenHash: tokenHash(raw), UserID: u.ID, AuthVersion: u.AuthVersion, ExpiresAt: time.Now().UTC().Add(ttl)}
	err = s.Store.Update("sessions", func(existing []byte) (any, error) {
		var all []Session
		if err := json.Unmarshal(existing, &all); err != nil {
			return nil, err
		}
		kept := make([]Session, 0, len(all)+1)
		for _, sess := range all {
			if sess.ExpiresAt.After(time.Now().UTC()) {
				kept = append(kept, sess)
			}
		}
		return append(kept, entry), nil
	})
	return raw, err
}
func (s *Service) AuthenticateSession(raw string) (User, error) {
	if len(raw) != 64 {
		return User{}, ErrInvalidCredentials
	}
	var all []Session
	if err := s.Store.Read("sessions", &all); err != nil {
		return User{}, err
	}
	digest := tokenHash(raw)
	for _, sess := range all {
		if sess.TokenHash == digest && time.Now().UTC().Before(sess.ExpiresAt) {
			u, err := s.getByID(sess.UserID)
			if err != nil {
				return User{}, ErrInvalidCredentials
			}
			if u.AuthVersion == sess.AuthVersion {
				return u, nil
			}
		}
	}
	return User{}, ErrInvalidCredentials
}
func (s *Service) RevokeSession(raw string) error {
	digest := tokenHash(raw)
	return s.Store.Update("sessions", func(existing []byte) (any, error) {
		var all []Session
		if err := json.Unmarshal(existing, &all); err != nil {
			return nil, err
		}
		kept := make([]Session, 0, len(all))
		for _, sess := range all {
			if sess.TokenHash != digest {
				kept = append(kept, sess)
			}
		}
		return kept, nil
	})
}
func (s *Service) Login(loginID, password string, ttl time.Duration) (PublicUser, string, error) {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	u, err := s.authenticate(loginID, password)
	if err != nil {
		return PublicUser{}, "", err
	}
	token, err := s.CreateSession(u, ttl)
	if err != nil {
		return PublicUser{}, "", err
	}
	return u.Public(), token, nil
}
func (s *Service) ChangePassword(u User, current, newPassword string) error {
	if err := ValidateNewPassword(newPassword); err != nil {
		return err
	}
	nextHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.Store.Update("users", func(existing []byte) (any, error) {
		var users []User
		if err := json.Unmarshal(existing, &users); err != nil {
			return nil, err
		}
		for i := range users {
			if users[i].ID != u.ID {
				continue
			}
			if !VerifyPassword(users[i].PasswordHash, current) {
				return nil, ErrInvalidCredentials
			}
			if VerifyPassword(users[i].PasswordHash, newPassword) {
				return nil, errors.New("new password must be different")
			}
			users[i].PasswordHash = nextHash
			users[i].MustChangePassword = false
			users[i].AuthVersion++
			return users, nil
		}
		return nil, ErrNoAccount
	})
}
func (s *Service) FindAdminCount() (int, error) {
	users, err := s.allUsers()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, u := range users {
		if u.Role == "admin" {
			count++
		}
	}
	return count, nil
}
func (s *Service) MustBeAdmin(u User) error {
	if u.Role != "admin" {
		return fmt.Errorf("forbidden")
	}
	return nil
}
