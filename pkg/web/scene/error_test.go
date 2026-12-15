package scene_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/quarterdeck/pkg/errors"
	"go.rtnl.ai/quarterdeck/pkg/web/scene"
)

var errTestPlain = errors.New("something went wrong")

// Checks that error pages show a status error's message without its code.
func TestError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{"Nil", nil, ""},
		{"PlainError", errTestPlain, "something went wrong"},
		{"StatusError", errors.ErrNotAllowed, "the requested action is not allowed"},
		{"WrappedStatusError", errors.Fmt("could not reset password: %w", errors.ErrNotAllowed), "the requested action is not allowed"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, scene.New(nil).Error(tc.err).Error, "the page must show the message without the status code")
		})
	}
}
