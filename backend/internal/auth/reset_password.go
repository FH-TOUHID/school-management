package auth

import (
	"encoding/json"
	"errors"
	"math"
)

var ErrResetForbidden = errors.New("password reset is not permitted")
var ErrResetSamePassword = errors.New("new password must be different")

// ResetStaffPassword requires a current administrator identity obtained from
// an authenticated session. It never changes account IDs or profile links.
func (s *Service) ResetStaffPassword(actor User, targetID, password string) error {
	if actor.Role != "admin" || actor.MustChangePassword || actor.ID == "" {
		return ErrResetForbidden
	}
	return s.resetPassword(targetID, password, &actor)
}

// ResetAdminPassword is for authorized OFFLINE server maintenance only.
// All processes accessing this data directory must be stopped first.
func (s *Service) ResetAdminPassword(expectedID, password string) error {
	return s.resetPassword(expectedID, password, nil)
}

func (s *Service) resetPassword(targetID, password string, actor *User) error {
	if targetID == "" {
		return ErrNoAccount
	}
	if err := ValidateNewPassword(password); err != nil {
		return err
	}
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	return s.Store.Update("users", func(raw []byte) (any, error) {
		var users []User
		if err := json.Unmarshal(raw, &users); err != nil {
			return nil, err
		}
		if users == nil {
			return nil, errors.New("invalid users collection")
		}
		if actor == nil && hasAuthority(users) { return nil, ErrResetForbidden }
		index, adminIndex, adminCount := -1, -1, 0
		for i, u := range users {
			if u.Role == "admin" {
				adminIndex = i
				adminCount++
			}
			if u.ID == targetID {
				if index >= 0 {
					return nil, errors.New("duplicate user ID")
				}
				index = i
			}
		}
		if adminCount != 1 {
			return nil, ErrResetForbidden
		}
		if actor != nil {
			a := users[adminIndex]
			if a.ID != actor.ID || a.AuthVersion != actor.AuthVersion || a.MustChangePassword {
				return nil, ErrResetForbidden
			}
		}
		if index < 0 {
			return nil, ErrNoAccount
		}
		u := &users[index]
		if actor == nil {
			if index != adminIndex {
				return nil, ErrResetForbidden
			}
		} else if u.Role != "teacher" && u.Role != "student" {
			return nil, ErrResetForbidden
		}
		if u.AuthVersion < 1 || u.AuthVersion == math.MaxInt {
			return nil, errors.New("invalid authentication version")
		}
		if VerifyPassword(u.PasswordHash, password) {
			return nil, ErrResetSamePassword
		}
		hash, err := HashPassword(password)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = hash
		u.MustChangePassword = actor != nil
		// Existing sessions fail authentication even if their file entries remain.
		u.AuthVersion++
		return users, nil
	})
}
