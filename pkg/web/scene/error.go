package scene

import "go.rtnl.ai/quarterdeck/pkg/errors"

type Error struct {
	Scene
	Error        string
	SupportEmail string
	Support      string
}

// Create an error scene with the given error message. If err has a StatusError in its
// chain, the page shows its message without the status code.
func (s Scene) Error(err error) *Error {
	e := &Error{
		Scene:        s,
		SupportEmail: "",
		Support:      "",
	}

	if err != nil {
		var serr *errors.StatusError
		if errors.As(err, &serr) {
			e.Error = serr.Message
		} else {
			e.Error = err.Error()
		}
	}

	return e
}
