package errors_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/quarterdeck/pkg/errors"
)

var (
	errTestPlain    = errors.New("from an error")
	errTestInternal = errors.New("secret internal failure")
	errTestNotFound = errors.Status(http.StatusNotFound, "resource not found")
	errTestConflict = errors.Status(http.StatusConflict, "resource already exists")
)

type stringer struct{}

func (stringer) String() string { return "from a stringer" }

// Checks that Status takes the message of the reply from each kind of value it accepts.
func TestStatus(t *testing.T) {
	tests := []struct {
		name     string
		err      any
		expected string
	}{
		{"Nil", nil, ""},
		{"Error", errTestPlain, "from an error"},
		{"String", "from a string", "from a string"},
		{"Stringer", stringer{}, "from a stringer"},
		{"Other", 42, "42"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			serr := errors.Status(http.StatusTeapot, tc.err)
			require.Equal(t, http.StatusTeapot, serr.Code, "the status error must keep its code")
			require.Equal(t, tc.expected, serr.Message, "the message must be taken from the value")
		})
	}

	serr := errors.Statusf(http.StatusBadRequest, "bad %s at %d", "value", 3)
	require.Equal(t, "bad value at 3", serr.Message, "Statusf must format the message")
	require.EqualError(t, serr, "[400] bad value at 3", "the error string is the code and the message")
}

// Checks that StatusCode finds the code of a StatusError anywhere in the chain of an
// error, and returns 500 for an error that has none so internal errors are never
// mistaken for client errors.
func TestStatusCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{"Nil", nil, http.StatusOK},
		{"StatusError", errTestNotFound, http.StatusNotFound},
		{"Wrapped", errors.Fmt("could not get user: %w", errTestNotFound), http.StatusNotFound},
		{"DoubleWrapped", errors.Fmt("handler: %w", errors.Fmt("could not get user: %w", errTestConflict)), http.StatusConflict},
		{"Joined", errors.Join(errTestInternal, errTestConflict), http.StatusConflict},
		{"Validation", errors.ValidationError(nil, errors.MissingField("email")), http.StatusBadRequest},
		{"NotStatus", errTestInternal, http.StatusInternalServerError},
		{"InvalidCode", errors.Status(42, "too low"), http.StatusInternalServerError},
		{"CodeTooHigh", errors.Status(600, "too high"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, errors.StatusCode(tc.err), "the code must come from the first status error in the chain")
		})
	}
}

// Checks the codes of the defined errors that reach API clients, so that a change to
// one of them is deliberate.
func TestClientErrorCodes(t *testing.T) {
	tests := []struct {
		err  error
		code int
	}{
		{errors.ErrBindJSON, http.StatusBadRequest},
		{errors.ErrAuthRequired, http.StatusUnauthorized},
		{errors.ErrEmailNotVerified, http.StatusUnauthorized},
		{errors.ErrFailedAuthentication, http.StatusUnauthorized},
		{errors.ErrCSRFRequestRejected, http.StatusForbidden},
		{errors.ErrNotAuthorized, http.StatusForbidden},
		{errors.ErrNotAllowed, http.StatusMethodNotAllowed},
		{errors.ErrNotAccepted, http.StatusNotAcceptable},
		{errors.ErrInternal, http.StatusInternalServerError},
		{errors.ErrNotFound, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			require.Equal(t, tc.code, errors.StatusCode(tc.err), "%q must reply with its status code; store errors such as ErrNotFound stay internal", tc.err)
		})
	}
}
