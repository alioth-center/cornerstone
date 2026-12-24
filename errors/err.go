package errors

import "github.com/pkg/errors"

func As(err error, target any) bool {
	return errors.As(err, target)
}

func Is(err error, target error) bool {
	return errors.Is(err, target)
}

func Wrap(err error, message string) error {
	return errors.Wrap(err, message)
}

func Unwrap(err error) error {
	return errors.Unwrap(err)
}
