package validator

import "testing"

func TestPhoneValidation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		// 6+ accepted numbers (including +251 and spaced forms)
		{name: "ethio telecom standard", input: "0911223344", want: true},
		{name: "safaricom standard", input: "0712345678", want: true},
		{name: "international +251 9", input: "+251911223344", want: true},
		{name: "international +251 7", input: "+251712345678", want: true},
		{name: "spaced local format", input: "0911 22 33 44", want: true},
		{name: "hyphenated international format", input: "+251-911-223-344", want: true},

		// 6+ refused numbers
		{name: "empty string", input: "", want: false},
		{name: "single char", input: "x", want: false},
		{name: "missing leading zero", input: "911223344", want: false},
		{name: "eleven digits", input: "09112233445", want: false},
		{name: "nine digits", input: "091122334", want: false},
		{name: "unsupported prefix 08", input: "0811223344", want: false},
		{name: "contains letters", input: "09112233ab", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			normalized := NormalizePhone(tc.input)
			got := Matches(normalized, PhoneRx)
			if got != tc.want {
				t.Errorf("NormalizePhone(%q) -> %q: Matches = %v, want %v", tc.input, normalized, got, tc.want)
			}
		})
	}
}

func TestInAndUnique(t *testing.T) {
	areas := []string{"Bole", "Kazanchis", "Piazza"}
	if !In("Bole", areas...) {
		t.Error("expected Bole to be in served areas")
	}
	if In("Ayat", areas...) {
		t.Error("expected Ayat not to be in served areas")
	}

	if !Unique([]string{"d1", "d2", "d3"}) {
		t.Error("expected unique slice to return true")
	}
	if Unique([]string{"d1", "d2", "d1"}) {
		t.Error("expected duplicate slice to return false")
	}
}
