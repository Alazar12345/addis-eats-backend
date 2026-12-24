package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Alazar12345/addis-eats-backend/internal/auth"
	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
)

func TestRequireRole(t *testing.T) {
	app := &application{}
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	wrapped := app.requireRole(user.RoleCustomer)(okHandler)

	tests := []struct {
		name   string
		claims *auth.Claims
		want   int
	}{
		{"missing claims fails closed", nil, http.StatusForbidden},
		{"allowed role passes", &auth.Claims{Subject: "u-almaz", Role: user.RoleCustomer}, http.StatusOK},
		{"wrong role rejected", &auth.Claims{Subject: "u-dawit", Role: user.RoleCourier}, http.StatusForbidden},
		{"unknown role fails closed", &auth.Claims{Subject: "u-x", Role: user.Role("admin")}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/orders", nil)
			if tt.claims != nil {
				req = req.WithContext(context.WithValue(req.Context(), userKey, *tt.claims))
			}
			rr := httptest.NewRecorder()
			wrapped.ServeHTTP(rr, req)
			if rr.Code != tt.want {
				t.Fatalf("got status %d, want %d", rr.Code, tt.want)
			}
		})
	}
}

func TestOrderAndDishPolicies(t *testing.T) {
	app := &application{}

	o := order.Order{
		ID:           "o-1",
		UserID:       "u-almaz",
		CourierID:    "u-dawit",
		RestaurantID: "u-kategna",
		Status:       order.Placed,
	}
	d := menu.Dish{ID: "d-1", RestaurantID: "u-kategna"}

	almaz := auth.Claims{Subject: "u-almaz", Role: user.RoleCustomer}
	otherCustomer := auth.Claims{Subject: "u-other", Role: user.RoleCustomer}
	dawit := auth.Claims{Subject: "u-dawit", Role: user.RoleCourier}
	otherCourier := auth.Claims{Subject: "u-c2", Role: user.RoleCourier}
	kategna := auth.Claims{Subject: "u-kategna", Role: user.RoleRestaurant}
	otherRest := auth.Claims{Subject: "u-r2", Role: user.RoleRestaurant}

	// canViewOrder
	if !app.canViewOrder(almaz, o) {
		t.Error("expected owner customer to view order")
	}
	if app.canViewOrder(otherCustomer, o) {
		t.Error("expected other customer NOT to view order (BOLA)")
	}
	if !app.canViewOrder(dawit, o) || app.canViewOrder(otherCourier, o) {
		t.Error("expected only assigned courier to view order")
	}
	if !app.canViewOrder(kategna, o) || app.canViewOrder(otherRest, o) {
		t.Error("expected only owning restaurant to view order")
	}

	// canCancelOrder
	if !app.canCancelOrder(almaz, o) {
		t.Error("expected owner customer to cancel placed order")
	}
	if app.canCancelOrder(dawit, o) {
		t.Error("expected courier NOT to cancel order")
	}

	// canModifyDish
	if !app.canModifyDish(kategna, d) || app.canModifyDish(otherRest, d) || app.canModifyDish(almaz, d) {
		t.Error("expected only owning restaurant to modify dish")
	}
}
