package model

// Sentinel errors shared across layers.
var (
	ErrNotFound      = err("resource not found")
	ErrAlreadyExists = err("resource already exists")
	ErrInvalidInput  = err("invalid input")
	ErrConflict      = err("state conflict")
	ErrUnauthorized  = err("unauthorized")
)

type sentinelError string

func (s sentinelError) Error() string { return string(s) }

type err string

func (e err) Error() string { return string(e) }

// ValidationError records a single field-level validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (v *ValidationError) Error() string { return v.Field + ": " + v.Message }

// ValidationErrors collects multiple field failures.
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "no validation errors"
	}
	if len(ve) == 1 {
		return ve[0].Error()
	}
	out := ve[0].Error()
	for _, e := range ve[1:] {
		out += "; " + e.Error()
	}
	return out
}

func (ve *ValidationErrors) Add(field, msg string) { *ve = append(*ve, ValidationError{Field: field, Message: msg}) }
func (ve ValidationErrors) HasErrors() bool        { return len(ve) > 0 }
