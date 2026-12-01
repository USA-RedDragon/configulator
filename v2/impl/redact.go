package impl

import "errors"

var errInvalidValue = errors.New("invalid value")

// Redact replaces err, the parse error of a field tagged secret:"true", with
// a fixed "invalid value" error. A parser's message can quote its input in
// an escaped or changed form, so err is neither shown nor wrapped. It returns
// nil for a nil err.
func Redact(err error, _ string) error {
	if err == nil {
		return nil
	}
	return errInvalidValue
}
