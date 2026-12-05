package auth

import (
	"encoding/json"
	"errors"
)

var ErrProtectedAccount = errors.New("Only student or teacher login accounts can be deleted")

// DeleteSchoolLogin is called only after the school layer has checked profile links
// while holding the shared directory lock. Revoke sessions before deleting credentials.
func (s *Service) DeleteSchoolLogin(id string) error {
	s.loginMu.Lock()
	defer s.loginMu.Unlock()
	u, e := s.getByID(id)
	if e != nil {
		return e
	}
	if u.Role != "teacher" && u.Role != "student" {
		return ErrProtectedAccount
	}
	if e = s.Store.Update("sessions", func(raw []byte) (any, error) {
		var all []Session
		if e := json.Unmarshal(raw, &all); e != nil {
			return nil, e
		}
		kept := make([]Session, 0, len(all))
		for _, sess := range all {
			if sess.UserID != id {
				kept = append(kept, sess)
			}
		}
		return kept, nil
	}); e != nil {
		return e
	}
	return s.Store.Update("users", func(raw []byte) (any, error) {
		var all []User
		if e := json.Unmarshal(raw, &all); e != nil {
			return nil, e
		}
		kept := make([]User, 0, len(all))
		found := false
		for _, v := range all {
			if v.ID == id {
				if v.Role != "student" && v.Role != "teacher" {
					return nil, ErrProtectedAccount
				}
				found = true
				continue
			}
			kept = append(kept, v)
		}
		if !found {
			return nil, ErrNoAccount
		}
		return kept, nil
	})
}
