package server

import (
	"context"
	nethttp "net/http"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/markbates/goth/gothic"
)

type AuthHandler struct {
}

func (h *AuthHandler) beginAuth(ctx http.Context) error {
	provider := ctx.Vars()["provider"]
	w := ctx.Response()
	r := ctx.Request()
	r = r.WithContext(
		context.WithValue(r.Context(), "provider", provider),
	)

	gothic.BeginAuthHandler(w, r)
	return nil
}

func (h *AuthHandler) getAuthCallbackFunction(ctx http.Context) error {
	provider := ctx.Vars()["provider"]
	w := ctx.Response()
	r := ctx.Request()

	r = r.WithContext(
		context.WithValue(r.Context(), "provider", provider),
	)

	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		return err
	}

	// return user
	token := user.Email

	nethttp.Redirect(w, r, "http://localhost:5173?token="+token, nethttp.StatusFound)
	return nil

}
