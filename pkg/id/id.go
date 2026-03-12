package id

import "github.com/google/uuid"

// New generates a new random UUID v4.
func New() string {
	return uuid.New().String()
}

// Parse validates and returns a UUID from its string representation.
// Returns an error if the string is not a valid UUID.
func Parse(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// MustParse is like Parse but panics on invalid input.
func MustParse(s string) uuid.UUID {
	return uuid.MustParse(s)
}

// IsValid reports whether s is a valid UUID string.
func IsValid(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
