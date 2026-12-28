package order

import "testing"

func TestCanTransitionToGrid(t *testing.T) {
	states := []Status{Placed, Accepted, Cooking, OnTheWay, Delivered}

	type tr struct{ from, to Status }
	want := map[tr]bool{
		{Placed, Accepted}:    true,
		{Accepted, Cooking}:   true,
		{Cooking, OnTheWay}:   true,
		{OnTheWay, Delivered}: true,
	}

	for _, from := range states {
		for _, to := range states {
			got := from.CanTransitionTo(to)
			expected := want[tr{from, to}]
			if got != expected {
				t.Errorf("%s.CanTransitionTo(%s) = %v, want %v", from, to, got, expected)
			}
		}
	}
}

func TestParseStatus(t *testing.T) {
	for _, s := range []Status{Placed, Accepted, Cooking, OnTheWay, Delivered} {
		got, ok := ParseStatus(s.String())
		if !ok || got != s {
			t.Errorf("ParseStatus(%q) = (%v, %v), want (%v, true)", s.String(), got, ok, s)
		}
	}
	if _, ok := ParseStatus("invalid"); ok {
		t.Error(`ParseStatus("invalid") = true, want false`)
	}
}
