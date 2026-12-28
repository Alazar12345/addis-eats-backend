package menu

import "errors"

var ErrNotFound = errors.New("dish not found")

type Dish struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id,omitempty"`
	ImageKey     string `json:"-"`
	ImageType    string `json:"-"`
	ImageURL     string `json:"image_url,omitempty"`
	Name         string `json:"name"`
	PriceSantim  int    `json:"price_santim"`
	IsFasting    bool   `json:"is_fasting"`
	Note         string `json:"note,omitempty"`
}

type Query struct {
	Fasting *bool
	Sort    string
}

func ValidSort(sort string) bool {
	switch sort {
	case "name", "price", "-price":
		return true
	default:
		return false
	}
}

type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
	Filter(q Query) ([]Dish, error)
	Page(q Query, page, limit int) ([]Dish, int, error)
	CursorPage(q Query, after string, limit int) ([]Dish, string, error)
	ETag() string
	SetImage(id, key, contentType string) error
}
