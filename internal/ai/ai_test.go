package ai

import (
	"context"
	"encoding/json"
	"testing"
)

func parseAndValidate(raw []byte) (Classification, error) {
	var out Classification
	if err := json.Unmarshal(raw, &out); err != nil {
		return Classification{}, ErrUnparseableReply
	}
	if !out.Valid() {
		return Classification{}, ErrUnexpectedCategory
	}
	return out, nil
}

func TestClassifyWhitelistAndHostileReplies(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantCat string
	}{
		{"valid late", `{"category":"late","confidence":0.95}`, "late"},
		{"invalid JSON", `not json at all`, CategoryUncategorised},
		{"unknown category", `{"category":"free_food","confidence":1.0}`, CategoryUncategorised},
		{"empty body", ``, CategoryUncategorised},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := parseAndValidate([]byte(tc.raw))
			got := CategoryUncategorised
			if err == nil {
				got = c.Category
			}
			if got != tc.wantCat {
				t.Fatalf("got %q, want %q", got, tc.wantCat)
			}
		})
	}
}

func TestStubClientAndQuotaGuard(t *testing.T) {
	stub := &StubClient{Category: "wrong_order", Confidence: 0.88}
	got, err := stub.Classify(context.Background(), "Missing injera")
	if err != nil || got.Category != "wrong_order" {
		t.Fatalf("unexpected stub result: %+v err=%v", got, err)
	}

	guard := NewQuotaGuard(2, 3)
	if !guard.Allow("u-1") || !guard.Allow("u-1") {
		t.Fatal("expected first two calls for u-1 to be allowed")
	}
	if guard.Allow("u-1") {
		t.Fatal("expected third call for u-1 to hit per-user quota")
	}
	if !guard.Allow("u-2") {
		t.Fatal("expected u-2 first call to be allowed under global cap")
	}
	if guard.Allow("u-2") {
		t.Fatal("expected fourth total call to hit global cap")
	}
}
