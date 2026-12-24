package order

import "strings"

// NormalizePhone strips spaces and hyphens and converts +251/251 Ethiopian
// mobile numbers to the canonical local 09XXXXXXXX / 07XXXXXXXX form.
func NormalizePhone(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	if strings.HasPrefix(s, "+251") {
		s = "0" + strings.TrimPrefix(s, "+251")
	} else if strings.HasPrefix(s, "251") && len(s) == 12 {
		s = "0" + strings.TrimPrefix(s, "251")
	}
	return s
}
