package api

import (
	"go.rtnl.ai/quarterdeck/pkg/auth/passwords"
	"go.rtnl.ai/quarterdeck/pkg/errors"
)

// Model for a change password request
type ProfilePassword struct {
	Current  string `json:"current,omitempty"`
	Password string `json:"password,omitempty"`
	Confirm  string `json:"confirm,omitempty"`
}

// Validate ensures that the password change request is valid and meets the minimum
// password requirements. Note that this method does not check the current password
// against the user's actual password and must be performed by any handler that has
// access to the database store.
func (p *ProfilePassword) Validate() (err error) {
	if p.Current == "" {
		err = errors.ValidationError(err, errors.MissingField("current"))
	}

	if p.Password == "" {
		err = errors.ValidationError(err, errors.MissingField("password"))
	} else if len(p.Password) < 8 {
		err = errors.ValidationError(err, errors.IncorrectField("password", "must be at least 8 characters long"))
	} else {
		// Validate password strength
		if _, verr := passwords.Strength(p.Password); verr != nil {
			err = errors.ValidationError(err, errors.InvalidField("password", verr))
		}
	}

	if p.Confirm == "" {
		err = errors.ValidationError(err, errors.MissingField("confirm"))
	} else if p.Password != p.Confirm {
		err = errors.ValidationError(err, errors.IncorrectField("confirm", "does not match the password"))
	}

	return err
}
