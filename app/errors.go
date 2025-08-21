package app

import "errors"

type Code string

const (
	CodeInvalid      Code = "invalid"
	CodeNotFound     Code = "not_found"
	CodeConflict     Code = "conflict"
	CodeUnauthorized Code = "unauthorized"
	CodeForbidden    Code = "forbidden"
	CodeInternal     Code = "internal"
)

type AppError struct {
	Code Code
	Msg  string
	Err  error
}

func (e *AppError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return string(e.Code)
}
func (e *AppError) Unwrap() error { return e.Err }

func Invalid(msg string) error  { return &AppError{Code: CodeInvalid, Msg: msg} }
func NotFound(msg string) error { return &AppError{Code: CodeNotFound, Msg: msg} }
func Conflict(msg string) error { return &AppError{Code: CodeConflict, Msg: msg} }
func Internal(err error) error  { return &AppError{Code: CodeInternal, Err: err} }

func CodeOf(err error) (Code, bool) {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Code, true
	}
	return "", false
}
