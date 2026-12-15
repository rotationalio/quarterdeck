package api_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/quarterdeck/pkg/api/v1"
	"go.rtnl.ai/quarterdeck/pkg/errors"
)

var (
	errTestPlain    = errors.New("something went wrong")
	errTestNotFound = errors.Status(http.StatusNotFound, "user not found")
)

// Checks that Error renders a status error's message without its code, and lists the
// invalid fields of validation errors in the details when there is more than one.
func TestError(t *testing.T) {
	multi := errors.ValidationError(nil, errors.MissingField("email"), errors.IncorrectField("password", "too short"))
	multiDetail := api.ErrorDetail{
		{Field: "email", Error: "missing email: this field is required"},
		{Field: "password", Error: "invalid field password: too short"},
	}

	tests := []struct {
		name     string
		err      any
		expected api.Reply
	}{
		{"Nil", nil, api.Unsuccessful},
		{"String", "bad request", api.Reply{Error: "bad request"}},
		{"PlainError", errTestPlain, api.Reply{Error: "something went wrong"}},
		{"StatusError", errTestNotFound, api.Reply{Error: "user not found"}},
		{"WrappedStatusError", errors.Fmt("could not get user: %w", errTestNotFound), api.Reply{Error: "user not found"}},
		{"OneField", errors.ValidationError(nil, errors.MissingField("email")), api.Reply{Error: "missing email: this field is required"}},
		{"ManyFields", multi, api.Reply{Error: "2 validation errors occurred", ErrorDetail: multiDetail}},
		{"WrappedManyFields", errors.Fmt("could not create user: %w", multi), api.Reply{Error: "2 validation errors occurred", ErrorDetail: multiDetail}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, api.Error(tc.err), "the reply must carry the message and, for several invalid fields, the details")
		})
	}
}
