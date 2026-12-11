package model

import "fmt"

// Kind classifies an application error so handlers can pick a status code.
type Kind int

// Error kinds.
const (
	KindValidation       Kind = iota + 1 // 400
	KindNotFound                         // 404
	KindConflict                         // 409
	KindInvalidReference                 // 422
)

// Error is a safe, client-facing application error.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Message }

// Validation reports invalid fields.
func Validation(fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Code: "VALIDATION_ERROR", Message: "request validation failed", Fields: fields}
}

// NotFound reports a missing resource.
func NotFound(resource string, id int) *Error {
	return &Error{Kind: KindNotFound, Code: "NOT_FOUND", Message: fmt.Sprintf("%s with id %d not found", resource, id)}
}

// Conflict reports a request that clashes with current state.
func Conflict(code, message string) *Error {
	return &Error{Kind: KindConflict, Code: code, Message: message}
}

// InvalidReference reports a body field that points to a missing record.
func InvalidReference(field, message string) *Error {
	return &Error{Kind: KindInvalidReference, Code: "INVALID_REFERENCE", Message: message, Fields: map[string]string{field: message}}
}
