package order

import "encoding/json"

type Status int

const (
	Placed Status = iota
	Accepted
	Cooking
	OnTheWay
	Delivered
)

func (s Status) String() string {
	switch s {
	case Placed:
		return "placed"
	case Accepted:
		return "accepted"
	case Cooking:
		return "cooking"
	case OnTheWay:
		return "on_the_way"
	case Delivered:
		return "delivered"
	default:
		return "unknown"
	}
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s Status) CanTransitionTo(next Status) bool {
	switch s {
	case Placed:
		return next == Accepted
	case Accepted:
		return next == Cooking
	case Cooking:
		return next == OnTheWay
	case OnTheWay:
		return next == Delivered
	default:
		return false
	}
}

func ParseStatus(s string) (Status, bool) {
	switch s {
	case "placed":
		return Placed, true
	case "accepted":
		return Accepted, true
	case "cooking":
		return Cooking, true
	case "on_the_way":
		return OnTheWay, true
	case "delivered":
		return Delivered, true
	default:
		return 0, false
	}
}
