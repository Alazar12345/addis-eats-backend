package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/auth"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"github.com/Alazar12345/addis-eats-backend/internal/user"
	"github.com/Alazar12345/addis-eats-backend/internal/validator"
)

type loginRequest struct {
	Phone    string `json:"phone" example:"0911223344"`
	Password string `json:"password" example:"customer123"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" example:"rt_9f2c8a..."`
}

type authUser struct {
	ID   string    `json:"id" example:"u-almaz"`
	Role user.Role `json:"role" example:"customer"`
}

type tokenPairData struct {
	AccessToken  string   `json:"access_token" example:"eyJhbGciOiJIUzI1NiIs..."`
	TokenType    string   `json:"token_type" example:"Bearer"`
	ExpiresIn    int      `json:"expires_in" example:"900"`
	RefreshToken string   `json:"refresh_token" example:"rt_9f2c8a..."`
	User         authUser `json:"user"`
}

type tokenPairResponse struct {
	Data tokenPairData `json:"data"`
}

// login godoc
// @Summary      Log in
// @Description  Authenticates a user by Ethiopian phone number and password, returning a 15-minute JWT access token and a single-use 7-day refresh token.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      loginRequest  true  "Login credentials"
// @Success      200      {object}  tokenPairResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      401      {object}  ErrorResponse
// @Failure      422      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/auth/login [post]
func (app *application) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in loginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	normalizedPhone := order.NormalizePhone(in.Phone)
	v := validator.New()
	v.Check(strings.TrimSpace(in.Phone) != "", "phone", "must be provided")
	v.Check(in.Password != "", "password", "must be provided")
	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	u, err := app.users.ByPhone(normalizedPhone)
	if err != nil {
		user.CheckDummyPassword(in.Password)
		loggerFrom(r).Info("failed login attempt", "phone", order.Phone(normalizedPhone))
		app.invalidCredentials(w)
		return
	}

	if !u.PasswordMatches(in.Password) {
		loggerFrom(r).Info("failed login attempt", "phone", u.Phone)
		app.invalidCredentials(w)
		return
	}

	access, refresh, err := app.auth.NewPair(u)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": tokenPairData{
			AccessToken:  access,
			TokenType:    "Bearer",
			ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
			RefreshToken: refresh,
			User: authUser{
				ID:   u.ID,
				Role: u.Role,
			},
		},
	})
}

// refresh godoc
// @Summary      Refresh access token
// @Description  Exchanges a valid single-use refresh token for a new access and refresh token pair, invalidating the old refresh token.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      refreshRequest  true  "Refresh token payload"
// @Success      200      {object}  tokenPairResponse
// @Failure      400      {object}  ErrorResponse
// @Failure      401      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /v1/auth/refresh [post]
func (app *application) refresh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in refreshRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if strings.TrimSpace(in.RefreshToken) == "" {
		app.invalidCredentials(w)
		return
	}

	rec, err := app.tokens.Lookup(in.RefreshToken)
	if err != nil || rec.ExpiresAt.Before(time.Now()) {
		app.invalidCredentials(w)
		return
	}

	app.tokens.Delete(rec.Hash)

	u, err := app.users.ByID(rec.UserID)
	if err != nil {
		app.invalidCredentials(w)
		return
	}

	access, newRefresh, err := app.auth.NewPair(u)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": tokenPairData{
			AccessToken:  access,
			TokenType:    "Bearer",
			ExpiresIn:    int(auth.AccessTokenTTL.Seconds()),
			RefreshToken: newRefresh,
			User: authUser{
				ID:   u.ID,
				Role: u.Role,
			},
		},
	})
}

// logout godoc
// @Summary      Log out
// @Description  Deletes the provided refresh token so no further access tokens can be minted from it. Existing access tokens remain valid until expiry (max 15 minutes).
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      refreshRequest  true  "Refresh token to revoke"
// @Success      204      {string}  string          "No Content"
// @Failure      400      {object}  ErrorResponse
// @Router       /v1/auth/logout [post]
func (app *application) logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	var in refreshRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "malformed JSON body")
		return
	}

	if strings.TrimSpace(in.RefreshToken) != "" {
		app.tokens.DeleteByRaw(in.RefreshToken)
	}

	w.WriteHeader(http.StatusNoContent)
}
