package errors_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/quarterdeck/pkg/errors"
)

var (
	errTestTurtle   = errors.New("not a turtle")
	errTestTooShort = errors.Status(http.StatusBadRequest, "password must be at least 8 characters")
)

func TestValidationError(t *testing.T) {
	t.Run("Nil", func(t *testing.T) {
		require.NoError(t, errors.ValidationError(nil, nil, nil, nil, nil), "no field errors must return nil so Validate can return it directly")
	})

	tests := []struct {
		name     string
		err      error
		errs     []*errors.FieldError
		expected string
	}{
		{
			"Single",
			nil,
			[]*errors.FieldError{errors.MissingField("foo")},
			"missing foo: this field is required",
		},
		{
			"SingleOnEmpty",
			make(errors.ValidationErrors, 0),
			[]*errors.FieldError{errors.MissingField("foo")},
			"missing foo: this field is required",
		},
		{
			"SingleSkipsNil",
			nil,
			[]*errors.FieldError{nil, errors.MissingField("foo"), nil},
			"missing foo: this field is required",
		},
		{
			"Multi",
			nil,
			[]*errors.FieldError{errors.MissingField("foo"), errors.MissingField("bar")},
			"2 validation errors occurred:\n  missing foo: this field is required\n  missing bar: this field is required",
		},
		{
			"MultiAppends",
			errors.ValidationErrors{errors.MissingField("foo")},
			[]*errors.FieldError{nil, errors.MissingField("bar"), nil},
			"2 validation errors occurred:\n  missing foo: this field is required\n  missing bar: this field is required",
		},
		{
			"OtherError",
			errTestTurtle,
			[]*errors.FieldError{errors.MissingField("foo")},
			"2 validation errors occurred:\n  invalid input: not a turtle\n  missing foo: this field is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := errors.ValidationError(tc.err, tc.errs...)
			require.EqualError(t, err, tc.expected, "the validation error must list every non-nil field error")
		})
	}
}

func TestOneOf(t *testing.T) {
	tests := []struct {
		name     string
		err      *errors.FieldError
		expected string
	}{
		{"MissingOne", errors.OneOfMissing("foo"), "missing foo: this field is required"},
		{"MissingTwo", errors.OneOfMissing("foo", "bar"), "missing one of foo or bar: at most one of these fields is required"},
		{"MissingThree", errors.OneOfMissing("foo", "bar", "zap"), "missing one of foo, bar, or zap: at most one of these fields is required"},
		{"TooManyTwo", errors.OneOfTooMany("foo", "bar"), "specify only one of foo or bar: at most one of these fields may be specified"},
		{"TooManyFour", errors.OneOfTooMany("foo", "bar", "zap", "baz"), "specify only one of foo, bar, zap, or baz: at most one of these fields may be specified"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, tc.err, tc.expected, "the message must list the fields with commas and or")
		})
	}

	require.Panics(t, func() { errors.OneOfMissing() }, "one of missing requires at least one field")
	require.Panics(t, func() { errors.OneOfTooMany("foo") }, "one of too many requires at least two fields")
}

func ExampleValidationErrors() {
	err := errors.ValidationError(
		nil,
		errors.MissingField("name"),
		errors.IncorrectField("ssn", "ssn should be 8 digits only"),
		nil,
		errors.MissingField("date_of_birth"),
		nil,
	)

	fmt.Println(err)
	// Output:
	// 	3 validation errors occurred:
	//   missing name: this field is required
	//   invalid field ssn: ssn should be 8 digits only
	//   missing date_of_birth: this field is required
}

func TestFieldError(t *testing.T) {
	tests := []struct {
		name     string
		err      *errors.FieldError
		expected string
	}{
		{"Subfield", errors.MissingField("last_name").Subfield("person"), "missing person.last_name: this field is required"},
		{"NestedSubfield", errors.IncorrectField("banner", "must have ## prefix").Subfield("prom.queen"), "invalid field prom.queen.banner: must have ## prefix"},
		{"SubfieldArray", errors.MissingField("last_name").SubfieldArray("persons", 0), "missing persons[0].last_name: this field is required"},
		{"ReadOnly", errors.ReadOnlyField("id"), "read-only field id: this field cannot be written by the user"},
		{"NoVerb", &errors.FieldError{Field: "email", Issue: "already taken"}, "email: already taken"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, tc.err, tc.expected, "the message must be the summary, the field path, and the issue")
		})
	}
}

// Checks that an invalid field's issue is the message of its error without the status
// code, and that errors.Is reports the error through the field and the validation
// errors.
func TestInvalidField(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		issue string
	}{
		{"StatusError", errTestTooShort, "password must be at least 8 characters"},
		{"WrappedStatusError", errors.Fmt("%w: got 5", errTestTooShort), "password must be at least 8 characters: got 5"},
		{"PlainError", errTestTurtle, "not a turtle"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := errors.InvalidField("password", tc.err)
			require.Equal(t, "password", field.Field, "the field error must name the field")
			require.Equal(t, tc.issue, field.Issue, "the issue must be the message of the error without the status code")
			require.EqualError(t, field, "invalid field password: "+tc.issue, "the message must summarize the field and the issue")
			require.ErrorIs(t, field, tc.err, "errors.Is must report the error through the field error")

			verrs := errors.ValidationError(nil, errors.MissingField("email"), field)
			require.ErrorIs(t, verrs, tc.err, "errors.Is must report the error through the validation errors")
			require.Equal(t, http.StatusBadRequest, errors.StatusCode(verrs), "the validation errors must be a 400 rather than the code of a field's error")
		})
	}
}

// Checks that errors.As finds validation errors as a 400 StatusError that carries the
// field errors, including through wrapping, and that the message is the field error
// when there is one and the number of field errors when there are more.
func TestValidationErrorsStatus(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
		fields  int
	}{
		{"One", errors.ValidationError(nil, errors.MissingField("name")), "missing name: this field is required", 1},
		{"Many", errors.ValidationError(nil, errors.MissingField("name"), errors.ReadOnlyField("id")), "2 validation errors occurred", 2},
		{"Wrapped", errors.Fmt("could not create user: %w", errors.ValidationError(nil, errors.MissingField("name"))), "missing name: this field is required", 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var serr *errors.StatusError
			require.True(t, errors.As(tc.err, &serr), "validation errors must be found as a StatusError so that they are rendered")
			require.Equal(t, http.StatusBadRequest, serr.Code, "validation errors are a bad request")
			require.Equal(t, tc.message, serr.Message, "the message summarizes the field errors")
			require.Len(t, serr.Fields, tc.fields, "the status error must carry every field error for the reply's details")

			var verrs errors.ValidationErrors
			require.True(t, errors.As(tc.err, &verrs), "errors.As must still find the validation errors themselves")
		})
	}

	var notStatus *errors.FieldError
	require.False(t, errors.ValidationErrors{errors.MissingField("name")}.As(&notStatus), "validation errors are only found as a StatusError")
}

// Checks that Map keys each field error by its field, which the HTML forms rely on.
func TestValidationErrorsMap(t *testing.T) {
	verrs := errors.ValidationErrors{errors.MissingField("email"), errors.IncorrectField("password", "too short")}
	expected := map[string]string{
		"email":    "missing email: this field is required",
		"password": "invalid field password: too short",
	}
	require.Equal(t, expected, verrs.Map(), "map must key each field error message by its field")
}
