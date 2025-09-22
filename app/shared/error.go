package shared

import "errors"

func NewError(err error, content string) error {
	return errors.New(content)
}

const (
    ErrUserNotFound       = "USER_NOT_FOUND"
    ErrInvalidCredentials = "INVALID_CREDENTIALS"
    ErrUnauthorized       = "UNAUTHORIZED"
    ErrBadRequest         = "BAD_REQUEST"
    ErrValidationFailed   = "VALIDATION_FAILED"
    ErrInternalServer     = "INTERNAL_SERVER_ERROR"
)
