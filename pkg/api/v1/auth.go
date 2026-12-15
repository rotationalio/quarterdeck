package api

import (
	"strings"
	"time"

	"go.rtnl.ai/quarterdeck/pkg/errors"
)

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	AutoLogout bool   `json:"auto_logout,omitempty"` // Optional flag to omit refresh token and persistent session
	Next       string `json:"next,omitempty"`        // Optional redirect URL after login
}

type LoginReply struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	LastLogin    time.Time `json:"last_login,omitempty"`
}

type AuthenticateRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Next         string `json:"next,omitempty"` // Optional redirect URL after authentication
}

type ReauthenticateRequest struct {
	RefreshToken string `json:"refresh_token"`
	Next         string `json:"next,omitempty"` // Optional redirect URL after re-authentication
}

type ResetPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordChangeRequest struct {
	URLVerification
	Password string `json:"password"`
	Confirm  string `json:"confirm"`
}

func (r *LoginRequest) Validate() (err error) {
	if r.Email == "" {
		err = errors.ValidationError(err, errors.MissingField("email"))
	}

	if r.Password == "" {
		err = errors.ValidationError(err, errors.MissingField("password"))
	} else if len(r.Password) < 8 {
		err = errors.ValidationError(err, errors.IncorrectField("password", "must be at least 8 characters long"))
	}

	return err
}

// Redirect returns the next URL to redirect to after a successful login.
// If no next URL is provided, it defaults to the root path ("/").
// TODO: should we allow this to be configurable?
func (r *LoginRequest) Redirect() string {
	// Check if we have a next URL to redirect to with the request.
	if r.Next != "" {
		return r.Next
	}

	// If all else fails, redirect to the root path.
	return "/"
}

func (r *AuthenticateRequest) Validate() (err error) {
	r.ClientID = strings.TrimSpace(r.ClientID)
	if r.ClientID == "" {
		err = errors.ValidationError(err, errors.MissingField("client_id"))
	}

	r.ClientSecret = strings.TrimSpace(r.ClientSecret)
	if r.ClientSecret == "" {
		err = errors.ValidationError(err, errors.MissingField("client_secret"))
	}
	return err
}

func (r *ReauthenticateRequest) Validate() (err error) {
	r.RefreshToken = strings.TrimSpace(r.RefreshToken)
	if r.RefreshToken == "" {
		err = errors.ValidationError(err, errors.MissingField("refresh_token"))
	}
	return err
}

// Validates a reset password change request, returning an error if the
// user's token is invalid or if the passwords are insecure or don't match.
func (r *ResetPasswordChangeRequest) Validate() (err error) {
	// Validate the verification token
	if err = r.URLVerification.Validate(); err != nil {
		return err
	}

	// Confirm the two entered passwords are valid and match
	password := ProfilePassword{
		Current:  "ignored",
		Password: r.Password,
		Confirm:  r.Confirm,
	}
	if err = password.Validate(); err != nil {
		return err
	}

	return nil
}
