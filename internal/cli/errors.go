package cli

import (
	"errors"
	"net"

	"github.com/hayatok/estat-cli/internal/estatapi"
)

type exitError struct {
	code    int
	message string
	cause   error
}

func (e *exitError) Error() string {
	if e.message != "" {
		return e.message
	}
	return e.cause.Error()
}

func (e *exitError) Unwrap() error {
	return e.cause
}

func usageError(message string) error {
	return &exitError{code: 2, message: message}
}

func configError(message string, cause error) error {
	return &exitError{code: 3, message: message, cause: cause}
}

func classifyError(err error) error {
	if err == nil {
		return nil
	}
	var existing *exitError
	if errors.As(err, &existing) {
		return err
	}
	var apiError *estatapi.APIError
	if errors.As(err, &apiError) {
		if apiError.APIStatus == 100 || apiError.StatusCode == 403 {
			return &exitError{code: 3, cause: err}
		}
		return &exitError{code: 4, cause: err}
	}
	var httpError *estatapi.HTTPError
	if errors.As(err, &httpError) {
		if httpError.StatusCode >= 500 || httpError.StatusCode == 429 {
			return &exitError{code: 5, cause: err}
		}
		return &exitError{code: 4, cause: err}
	}
	var networkError net.Error
	if errors.As(err, &networkError) {
		return &exitError{code: 5, cause: err}
	}
	return &exitError{code: 6, cause: err}
}

func ExitCode(err error) int {
	var target *exitError
	if errors.As(err, &target) {
		return target.code
	}
	return 1
}
