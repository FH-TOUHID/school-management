package auth

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// AdminReplacement reports a committed account replacement separately from
// best-effort removal of obsolete session records. Removed user IDs cannot
// authenticate, even if session cleanup fails.
type AdminReplacement struct {
	Admin               PublicUser
	SessionCleanupError error
}

// CurrentAdmin returns the sole administrator's public identity.
func (s *Service) CurrentAdmin() (PublicUser, error) {
	users, err := s.allUsers()
	if err != nil {
		return PublicUser{}, err
	}
	index, err := soleAdminIndex(users)
	if err != nil {
		return PublicUser{}, err
	}
	return users[index].Public(), nil
}

func soleAdminIndex(users []User) (int, error) {
	index := -1
	for i, u := range users {
		if u.Role == "admin" {
			if index >= 0 {
				return -1, errors.New("multiple admins found; refusing replacement")
			}
			index = i
		}
	}
	if index < 0 {
		return -1, errors.New("no admin found; use create-admin for initial setup")
	}
	if users[index].ID == "" {
		return -1, errors.New("invalid admin ID")
	}
	return index, nil
}

// ReplaceAdmin is an OFFLINE maintenance operation. Stop all processes using
// this data directory first. It replaces exactly one existing admin, using
// a new ID so historical actor references are not reassigned to another person.
// The user-file update is atomic. No school records or other accounts change.
func (s *Service) ReplaceAdmin(expectedID, name, loginID, password string) (AdminReplacement, error) {
	name = strings.TrimSpace(name)
	loginID = normalizeLoginID(loginID)
	if name == "" || len(name) > 100 || len(loginID) < 3 || len(loginID) > 100 || strings.ContainsAny(loginID, " \t\r\n") {
		return AdminReplacement{}, errors.New("invalid name or login ID")
	}
	if err := ValidateNewPassword(password); err != nil {
		return AdminReplacement{}, err
	}
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	// Fail before changing users if existing session storage is unreadable.
	var sessions []Session
	if err := s.Store.Read("sessions", &sessions); err != nil {
		return AdminReplacement{}, err
	}
	if sessions == nil {
		return AdminReplacement{}, errors.New("invalid sessions collection")
	}
	id, err := randomHex(16)
	if err != nil {
		return AdminReplacement{}, err
	}
	var next User
	err = s.Store.Update("users", func(existing []byte) (any, error) {
		var users []User
		if err := json.Unmarshal(existing, &users); err != nil {
			return nil, err
		}
		if hasAuthority(users) { return nil, ErrAuthorityDenied }
		i, err := soleAdminIndex(users)
		if err != nil {
			return nil, err
		}
		old := users[i]
		if old.ID != expectedID {
			return nil, errors.New("current admin changed; rerun the command")
		}
		for _, u := range users {
			if normalizeLoginID(u.LoginID) == loginID {
				return nil, ErrLoginExists
			}
			if u.ID == id {
				return nil, errors.New("generated ID collision; rerun the command")
			}
		}
		if VerifyPassword(old.PasswordHash, password) {
			return nil, errors.New("new password must differ from previous admin password")
		}
		hash, err := HashPassword(password)
		if err != nil {
			return nil, err
		}
		next = User{ID: id, LoginID: loginID, Name: name, Role: "admin", PasswordHash: hash, AuthVersion: 1, CreatedAt: time.Now().UTC()}
		users[i] = next
		return users, nil
	})
	if err != nil {
		return AdminReplacement{}, err
	}
	// Even if this second file update fails, the old account no longer exists;
	// AuthenticateSession cannot resolve its user ID, so old tokens are invalid.
	cleanupErr := s.Store.Update("sessions", func(existing []byte) (any, error) {
		var all []Session
		if err := json.Unmarshal(existing, &all); err != nil {
			return nil, err
		}
		if all == nil {
			return nil, errors.New("invalid sessions collection")
		}
		kept := make([]Session, 0, len(all))
		for _, sess := range all {
			if sess.UserID != expectedID {
				kept = append(kept, sess)
			}
		}
		return kept, nil
	})
	return AdminReplacement{Admin: next.Public(), SessionCleanupError: cleanupErr}, nil
}
