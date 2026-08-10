package apperrors
// TODO: package на apperr

import "errors"

// TODO: Исправить Error на err
var (
	ErrorNotFound        = errors.New("not found")
	ErrorInvalidArgument = errors.New("invalid argument")
	ErrorConflict        = errors.New("error conflict")
)
