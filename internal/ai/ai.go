package ai

import (
	"context"
	"errors"
	"slices"
)

const CategoryUncategorised = "uncategorised"

var (
	ValidCategories       = []string{"late", "wrong_order", "quality", "payment"}
	ErrUnparseableReply   = errors.New("ai: unparseable JSON reply")
	ErrUnexpectedCategory = errors.New("ai: category not in whitelist")
	ErrQuotaExceeded      = errors.New("ai: daily quota or cost cap exceeded")
)

type Classification struct {
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
}

func (c Classification) Valid() bool {
	return slices.Contains(ValidCategories, c.Category)
}

type Client interface {
	Classify(ctx context.Context, text string) (Classification, error)
	Describe(ctx context.Context, name string, priceETB string) (string, error)
}

// StubClient is used for offline tests and local development without API keys.
type StubClient struct {
	Category   string
	Confidence float64
	Err        error
}

func (s *StubClient) Classify(_ context.Context, _ string) (Classification, error) {
	if s.Err != nil {
		return Classification{}, s.Err
	}
	cat := s.Category
	if cat == "" {
		cat = "late"
	}
	conf := s.Confidence
	if conf == 0 {
		conf = 0.9
	}
	return Classification{Category: cat, Confidence: conf}, nil
}

func (s *StubClient) Describe(_ context.Context, name, priceETB string) (string, error) {
	if s.Err != nil {
		return "", s.Err
	}
	return name + " — freshly prepared in Addis Ababa (" + priceETB + " ETB).", nil
}
