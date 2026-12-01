package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// UserError keeps the untranslated format and arguments separate across D-Bus.
type UserError struct {
	Format string   `json:"format"`
	Args   []string `json:"args,omitempty"`
}

// Userf requires a literal format for xgettext and %s/%v verbs for stringified arguments.
func Userf(format string, args ...any) *UserError {
	e := &UserError{Format: format}
	for _, a := range args {
		e.Args = append(e.Args, fmt.Sprint(a))
	}
	return e
}

func (e *UserError) Error() string {
	if len(e.Args) == 0 {
		return e.Format
	}
	args := make([]any, len(e.Args))
	for i, a := range e.Args {
		args[i] = a
	}
	return fmt.Sprintf(e.Format, args...)
}

const userErrPrefix = "chassis-usererr:"

func EncodeUserError(err error) string {
	var ue *UserError
	if !errors.As(err, &ue) {
		return err.Error()
	}
	b, jerr := json.Marshal(ue)
	if jerr != nil {
		return err.Error()
	}
	return userErrPrefix + string(b)
}

func DecodeUserError(msg string) (*UserError, bool) {
	rest, ok := strings.CutPrefix(msg, userErrPrefix)
	if !ok {
		return nil, false
	}
	var ue UserError
	if json.Unmarshal([]byte(rest), &ue) != nil || ue.Format == "" {
		return nil, false
	}
	return &ue, true
}
