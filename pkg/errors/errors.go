package errors

import (
	"errors"
	"fmt"
)

var (
	// HTTP Server Errors
	ErrMethodNotFound   = errors.New("resource not found")
	ErrMethodNotAllowed = errors.New("method not allowed")
	ErrNotAccepted      = errors.New("this content type is not accepted at this endpoint")
	ErrNotModified      = errors.New("content has not been modified since the last request")

	// Store/Database Errors
	ErrInvalidDSN           = errors.New("invalid database DSN")
	ErrDatabase             = errors.New("database error")
	ErrReadOnly             = errors.New("cannot perform operation in read-only mode")
	ErrMissingAssociation   = errors.New("associated record(s) not cached on model")
	ErrMissingReference     = errors.New("missing id of foreign key reference")
	ErrNotFound             = errors.New("record not found")
	ErrAlreadyExists        = errors.New("record already exists in database")
	ErrForeignKeyViolation  = errors.New("foreign key violation")
	ErrInvalidLicenseSecret = errors.New("license secret must be 32 bytes")

	// Authentication errors
	ErrInvalidOAuthState = errors.New("oauth state mismatch: possible CSRF attack")
	ErrInvalidUserInfo   = errors.New("user info returned from OAuth provider is invalid")
	ErrDomainNotAllowed  = errors.New("email domain not allowed")
	ErrInvalidRequestID  = errors.New("invalid request ID")

	// Development errors
	ErrUnknown        = errors.New("an unknown error occurred")
	ErrNoDatabase     = errors.New("database not initialized")
	ErrNotImplemented = errors.New("this operation is not implemented")

	// Endeavor errors
	ErrMissingCredentials  = errors.New("missing Endeavor API credentials")
	ErrEndeavorAuth        = errors.New("failed to authenticate with Endeavor API")
	ErrEndeavorDisabled    = errors.New("the Endeavor agent is not enabled")
	ErrUnexpectedAgentData = errors.New("unexpected data returned from Daybreak agent")
	ErrResolveStubFailure  = errors.New("simulated company resolve failure")
)

// In is a helper function to check if an error is in a list of errors.
func In(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// Reduce namespacing conflicts by adding error functions from the errors package.
var (
	New    = errors.New
	Fmt    = fmt.Errorf
	Is     = errors.Is
	As     = errors.As
	Join   = errors.Join
	Unwrap = errors.Unwrap
)
