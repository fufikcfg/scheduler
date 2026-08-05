package apperrors

import "errors"

var (
	ErrorNotFound        = errors.New("not found")
	ErrorInvalidArgument = errors.New("invalid argument")
	ErrorConflict        = errors.New("error conflict")
)
