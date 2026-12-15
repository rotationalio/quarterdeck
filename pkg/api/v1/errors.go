package api

import (
	"encoding/json"
	"fmt"

	"go.rtnl.ai/quarterdeck/pkg/errors"
)

//===========================================================================
// Standard Error Handling
//===========================================================================

var (
	Unsuccessful  = Reply{Success: false}
	NotFound      = Reply{Success: false, Error: "resource not found"}
	NotAllowed    = Reply{Success: false, Error: "method not allowed"}
	InternalError = Reply{Success: false, Error: "an internal error occurred"}
)

var (
	ErrInvalidRejection     = errors.ErrInvalidRejection
	ErrInvalidTimestamp     = errors.ErrInvalidTimestamp
	ErrParsingIVMS101Person = errors.ErrParsingIVMS101Person
	ErrUnknownEncoding      = errors.ErrUnknownEncoding
)

// Construct a new response for an error or simply return unsuccessful. If err has a
// StatusError in its chain, such as validation errors, the reply carries its message
// without the status code, and lists the invalid fields when there is more than one.
func Error(err any) Reply {
	if err == nil {
		return Unsuccessful
	}

	rep := Reply{Success: false}
	switch err := err.(type) {
	case error:
		var serr *errors.StatusError
		if !errors.As(err, &serr) {
			rep.Error = err.Error()
			break
		}

		rep.Error = serr.Message
		if len(serr.Fields) > 1 {
			rep.ErrorDetail = make(ErrorDetail, 0, len(serr.Fields))
			for _, field := range serr.Fields {
				rep.ErrorDetail = append(rep.ErrorDetail, &DetailError{
					Field: field.Field,
					Error: field.Error(),
				})
			}
		}
	case string:
		rep.Error = err
	case fmt.Stringer:
		rep.Error = err.String()
	case json.Marshaler:
		data, e := err.MarshalJSON()
		if e != nil {
			panic(err)
		}
		rep.Error = string(data)
	default:
		rep.Error = "unhandled error response"
	}

	return rep
}

//===========================================================================
// Detail Error
//===========================================================================

type ErrorDetail []*DetailError

type DetailError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

//===========================================================================
// Field Validation Errors
//===========================================================================

// TODO(sc-42223): these aliases keep the Validate methods compiling while they move to
// the helpers in pkg/errors; remove them once nothing in this package uses them.
type (
	FieldError       = errors.FieldError
	ValidationErrors = errors.ValidationErrors
)

var (
	MissingField    = errors.MissingField
	IncorrectField  = errors.IncorrectField
	ReadOnlyField   = errors.ReadOnlyField
	OneOfMissing    = errors.OneOfMissing
	OneOfTooMany    = errors.OneOfTooMany
	ValidationError = errors.ValidationError
)
