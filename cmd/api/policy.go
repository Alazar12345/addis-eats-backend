package main

import (
	"github.com/Alazar12345/addis-eats-backend/internal/auth"
	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
)

// canViewOrder enforces object-level read access (deny by default).
func (app *application) canViewOrder(claims auth.Claims, o order.Order) bool {
	switch claims.Role {
	case user.RoleCustomer:
		return o.UserID == claims.Subject
	case user.RoleCourier:
		return o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return o.RestaurantID == claims.Subject
	default:
		return false
	}
}

// canModifyOrder enforces object-level write access (deny by default).
func (app *application) canModifyOrder(claims auth.Claims, o order.Order) bool {
	switch claims.Role {
	case user.RoleCustomer:
		return o.UserID == claims.Subject && o.Status == order.Placed
	case user.RoleCourier:
		return o.CourierID == claims.Subject
	case user.RoleRestaurant:
		return o.RestaurantID == claims.Subject
	default:
		return false
	}
}

// canCancelOrder checks whether a caller may cancel a specific order.
func (app *application) canCancelOrder(claims auth.Claims, o order.Order) bool {
	if o.Status != order.Placed {
		return false
	}
	return claims.Role == user.RoleCustomer && o.UserID == claims.Subject
}

// canModifyDish enforces restaurant ownership on menu items.
func (app *application) canModifyDish(claims auth.Claims, d menu.Dish) bool {
	return claims.Role == user.RoleRestaurant && d.RestaurantID == claims.Subject
}
