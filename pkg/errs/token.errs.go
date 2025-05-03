package errs

import "errors"

var (
	ErrJWTInvalidToken      = errors.New("jwt invalid token")
	ErrJWTInvalidCliams     = errors.New("jwt invalid  caims")
	ErrJWTUnexpectedSign = errors.New("jwt unexpected signing method")
)
