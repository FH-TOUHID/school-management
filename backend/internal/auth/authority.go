package auth

import (
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

const AuthorityRole = "super_admin"

var ErrAuthorityDenied = errors.New("authority verification failed")
var ErrAuthorityConflict = errors.New("account state changed; refresh and try again")
var ErrAuthorityInput = errors.New("invalid authority request; check names, passwords and recovery keys")

type AuthorityEvent struct {
	At              time.Time `json:"at"`
	Action          string    `json:"action"`
	ActorID         string    `json:"actorId"`
	TargetID        string    `json:"targetId"`
	TargetName      string    `json:"targetName"`
	TargetLoginID   string    `json:"targetLoginId"`
	PreviousID      string    `json:"previousId,omitempty"`
	PreviousLoginID string    `json:"previousLoginId,omitempty"`
	PreviousName    string    `json:"previousName,omitempty"`
}
type AuthorityInput struct {
	Action          string `json:"action"`
	Key             string `json:"key"`
	NextKey         string `json:"nextKey"`
	Name            string `json:"name"`
	LoginID         string `json:"loginId"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	CurrentPassword string `json:"currentPassword"`
	TargetID        string `json:"targetId"`
	SchoolName      string `json:"schoolName"`
	Designation     string `json:"designation"`
}
type AuthorityView struct {
	Admin       *PublicUser      `json:"admin"`
	Authority   PublicUser       `json:"authority"`
	SchoolName  string           `json:"schoolName"`
	Designation string           `json:"designation"`
	Audit       []AuthorityEvent `json:"audit"`
}

// The recovery verifier is a digest of a cryptographically random 256-bit key,
// never the raw key. Passwords still use the existing PBKDF2 implementation.
func validAuthorityKey(v string) bool {
	if len(v) != 64 || v != strings.ToLower(v) {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil
}
func authorityKeyMatches(hash, key string) bool {
	return validAuthorityKey(key) && len(hash) == 64 && subtle.ConstantTimeCompare([]byte(hash), []byte(tokenHash(key))) == 1
}
func hasAuthority(users []User) bool {
	for _, u := range users {
		if u.Role == AuthorityRole {
			return true
		}
	}
	return false
}
func authorityIndices(users []User) (int, int, error) {
	a, b := -1, -1
	ids := map[string]bool{}
	logins := map[string]bool{}
	if users == nil {
		return -1, -1, ErrAuthorityConflict
	}
	for i, u := range users {
		login := normalizeLoginID(u.LoginID)
		if u.ID == "" || login == "" || ids[u.ID] || logins[login] || u.AuthVersion < 1 {
			return -1, -1, ErrAuthorityConflict
		}
		ids[u.ID] = true
		logins[login] = true
		switch u.Role {
		case AuthorityRole:
			if a >= 0 {
				return -1, -1, ErrAuthorityConflict
			}
			a = i
		case "admin":
			if b >= 0 {
				return -1, -1, ErrAuthorityConflict
			}
			b = i
		case "teacher", "student":
		default:
			return -1, -1, ErrAuthorityConflict
		}
	}
	return a, b, nil
}
func (s *Service) AuthorityInitialized() (bool, error) {
	users, e := s.allUsers()
	if e != nil {
		return false, e
	}
	a, _, e := authorityIndices(users)
	return a >= 0, e
}
func authorityActor(u, actor User) bool {
	return u.Role == AuthorityRole && actor.Role == AuthorityRole && u.ID == actor.ID && u.AuthVersion == actor.AuthVersion && !u.MustChangePassword && !actor.MustChangePassword
}
func (s *Service) AuthorityOverview(actor User) (AuthorityView, error) {
	users, e := s.allUsers()
	if e != nil {
		return AuthorityView{}, e
	}
	a, b, e := authorityIndices(users)
	if e != nil {
		return AuthorityView{}, e
	}
	if a < 0 || !authorityActor(users[a], actor) {
		return AuthorityView{}, ErrAuthorityDenied
	}
	u := users[a]
	v := AuthorityView{Authority: u.Public(), SchoolName: u.SchoolName, Designation: u.Designation, Audit: append([]AuthorityEvent{}, u.AuthorityAudit...)}
	if b >= 0 {
		p := users[b].Public()
		v.Admin = &p
	}
	return v, nil
}
func authorityText(v string) bool { return strings.TrimSpace(v) != "" && len(v) <= 100 }
func authorityNewUser(users []User, p AuthorityInput, role string) (User, error) {
	name, login := strings.TrimSpace(p.Name), normalizeLoginID(p.LoginID)
	if !authorityText(name) || len(login) < 3 || len(login) > 100 || strings.ContainsAny(login, " \t\r\n") {
		return User{}, ErrAuthorityInput
	}
	for _, u := range users {
		if normalizeLoginID(u.LoginID) == login {
			return User{}, ErrLoginExists
		}
	}
	hash, e := HashPassword(p.Password)
	if e != nil {
		return User{}, e
	}
	id, e := randomHex(16)
	if e != nil {
		return User{}, e
	}
	for _, u := range users {
		if u.ID == id {
			return User{}, ErrAuthorityConflict
		}
	}
	return User{ID: id, Name: name, LoginID: login, Role: role, PasswordHash: hash, AuthVersion: 1, MustChangePassword: role == "admin", CreatedAt: time.Now().UTC()}, nil
}
func authoritySetPassword(u *User, p AuthorityInput, temporary bool) error {
	if u.AuthVersion == math.MaxInt {
		return ErrAuthorityConflict
	}
	if VerifyPassword(u.PasswordHash, p.Password) {
		return ErrAuthorityInput
	}
	h, e := HashPassword(p.Password)
	if e != nil {
		return e
	}
	u.PasswordHash = h
	u.AuthVersion++
	u.MustChangePassword = temporary
	return nil
}
func authorityEvent(action, actor string, target, previous User) AuthorityEvent {
	return AuthorityEvent{At: time.Now().UTC(), Action: action, ActorID: actor, TargetID: target.ID, TargetName: target.Name, TargetLoginID: target.LoginID, PreviousID: previous.ID, PreviousLoginID: previous.LoginID, PreviousName: previous.Name}
}

// Changes to credentials, key digest and audit are committed together inside the
// existing users.json atomic update. No academic collection is modified.
func (s *Service) ChangeAuthority(actor User, setupKey string, p AuthorityInput) error {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	return s.Store.Update("users", func(raw []byte) (any, error) {
		var users []User
		if e := json.Unmarshal(raw, &users); e != nil {
			return nil, e
		}
		a, b, e := authorityIndices(users)
		if e != nil {
			return nil, e
		}
		switch p.Action {
		case "setup":
			if a >= 0 || !validAuthorityKey(setupKey) || !authorityKeyMatches(tokenHash(setupKey), p.Key) {
				return nil, ErrAuthorityDenied
			}
		case "recover-reset", "recover-replace":
			if a < 0 || !authorityKeyMatches(users[a].RecoveryHash, p.Key) {
				return nil, ErrAuthorityDenied
			}
		case "create-admin", "replace-admin", "reset-admin", "rotate-key":
			if a < 0 || !authorityActor(users[a], actor) || !VerifyPassword(users[a].PasswordHash, p.CurrentPassword) {
				return nil, ErrAuthorityDenied
			}
			if p.Action == "rotate-key" && !authorityKeyMatches(users[a].RecoveryHash, p.Key) {
				return nil, ErrAuthorityDenied
			}
		default:
			return nil, ErrAuthorityInput
		}
		if p.Action != "rotate-key" && (p.Password != p.ConfirmPassword || ValidateNewPassword(p.Password) != nil) {
			return nil, ErrAuthorityInput
		}
		if p.Action == "setup" || p.Action == "recover-reset" || p.Action == "recover-replace" || p.Action == "rotate-key" {
			if !validAuthorityKey(p.NextKey) || p.NextKey == p.Key {
				return nil, ErrAuthorityInput
			}
		}
		switch p.Action {
		case "setup":
			if !authorityText(p.SchoolName) || !authorityText(p.Designation) {
				return nil, ErrAuthorityInput
			}
			u, e := authorityNewUser(users, p, AuthorityRole)
			if e != nil {
				return nil, e
			}
			u.SchoolName = strings.TrimSpace(p.SchoolName)
			u.Designation = strings.TrimSpace(p.Designation)
			u.RecoveryHash = tokenHash(p.NextKey)
			u.AuthorityAudit = []AuthorityEvent{authorityEvent(p.Action, "installation", u, User{})}
			return append(users, u), nil
		case "recover-reset":
			previous := users[a]
			if e := authoritySetPassword(&users[a], p, false); e != nil {
				return nil, e
			}
			users[a].RecoveryHash = tokenHash(p.NextKey)
			users[a].AuthorityAudit = append(users[a].AuthorityAudit, authorityEvent(p.Action, "school-recovery", users[a], previous))
		case "recover-replace":
			if !authorityText(p.Designation) {
				return nil, ErrAuthorityInput
			}
			old := users[a]
			if VerifyPassword(old.PasswordHash, p.Password) {
				return nil, ErrAuthorityInput
			}
			u, e := authorityNewUser(users, p, AuthorityRole)
			if e != nil {
				return nil, e
			}
			u.SchoolName = old.SchoolName
			u.Designation = strings.TrimSpace(p.Designation)
			u.RecoveryHash = tokenHash(p.NextKey)
			u.AuthorityAudit = append(old.AuthorityAudit, authorityEvent(p.Action, "school-recovery", u, old))
			users[a] = u
		case "create-admin":
			if b >= 0 {
				return nil, ErrAuthorityConflict
			}
			u, e := authorityNewUser(users, p, "admin")
			if e != nil {
				return nil, e
			}
			users[a].AuthorityAudit = append(users[a].AuthorityAudit, authorityEvent(p.Action, actor.ID, u, User{}))
			users = append(users, u)
		case "replace-admin":
			if b < 0 || users[b].ID != p.TargetID {
				return nil, ErrAuthorityConflict
			}
			old := users[b]
			if VerifyPassword(old.PasswordHash, p.Password) {
				return nil, ErrAuthorityInput
			}
			u, e := authorityNewUser(users, p, "admin")
			if e != nil {
				return nil, e
			}
			users[b] = u
			users[a].AuthorityAudit = append(users[a].AuthorityAudit, authorityEvent(p.Action, actor.ID, u, old))
		case "reset-admin":
			if b < 0 || users[b].ID != p.TargetID {
				return nil, ErrAuthorityConflict
			}
			old := users[b]
			if e := authoritySetPassword(&users[b], p, true); e != nil {
				return nil, e
			}
			users[a].AuthorityAudit = append(users[a].AuthorityAudit, authorityEvent(p.Action, actor.ID, users[b], old))
		case "rotate-key":
			if users[a].AuthVersion == math.MaxInt {
				return nil, ErrAuthorityConflict
			}
			users[a].RecoveryHash = tokenHash(p.NextKey)
			users[a].AuthVersion++
			users[a].AuthorityAudit = append(users[a].AuthorityAudit, authorityEvent(p.Action, actor.ID, users[a], User{}))
		}
		return users, nil
	})
}
