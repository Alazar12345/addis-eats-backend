package validator

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// PhoneRx matches Ethiopian mobile numbers (09 or 07 followed by 8 digits).
var PhoneRx = regexp.MustCompile(`^0[79][0-9]{8}$`)

// MaxOrderSantim caps dish/order amounts at 5,000.00 ETB (500,000 santim).
const MaxOrderSantim = 5_000_00

type Error struct {
	Fields map[string]string
}

func (e *Error) Error() string {
	return fmt.Sprintf("validation failed on %d field(s)", len(e.Fields))
}

type Validator struct {
	Errors map[string]string
}

func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

func (v *Validator) AddError(field, message string) {
	if _, exists := v.Errors[field]; !exists {
		v.Errors[field] = message
	}
}

func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.AddError(field, message)
	}
}

func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

func In[T comparable](value T, list ...T) bool {
	return slices.Contains(list, value)
}

func Unique[T comparable](values []T) bool {
	seen := make(map[T]struct{}, len(values))
	for _, v := range values {
		if _, exists := seen[v]; exists {
			return false
		}
		seen[v] = struct{}{}
	}
	return true
}

// NormalizePhone strips spaces and hyphens and rewrites a leading +251 to 0.
func NormalizePhone(raw string) string {
	cleaned := strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(raw))
	if strings.HasPrefix(cleaned, "+251") {
		cleaned = "0" + strings.TrimPrefix(cleaned, "+251")
	}
	return cleaned
}
