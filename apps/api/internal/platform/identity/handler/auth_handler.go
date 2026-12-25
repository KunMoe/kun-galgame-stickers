package handler

import (
	"net/http"

	"kun-galgame-sticker-api/internal/middleware"
	"kun-galgame-sticker-api/internal/platform/identity/dto"
	"kun-galgame-sticker-api/internal/platform/identity/service"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/request"
	"kun-galgame-sticker-api/pkg/response"
)

type AuthHandler struct {
	svc     *service.AuthService
	session *middleware.Session
}

func New(svc *service.AuthService, session *middleware.Session) *AuthHandler {
	return &AuthHandler{svc: svc, session: session}
}

func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	req, appErr := request.JSON[dto.CallbackRequest](r)
	if appErr != nil {
		response.Error(w, errors.ErrBadRequest("invalid body"))
		return
	}
	tokens, user, appErr := h.svc.Callback(r.Context(), req.Code, req.CodeVerifier)
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	h.session.Persist(w, tokens, user)
	response.OK(w, h.svc.Me(r.Context(), user))
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.svc.Revoke(r.Context(), h.session.RefreshToken(r))
	h.session.Clear(w)
	response.OK(w, nil)
}

func (h *AuthHandler) Me(r *http.Request) (any, *errors.AppError) {
	user := middleware.CurrentUser(r.Context())
	if user == nil {
		return nil, errors.ErrUnauthorized("not signed in")
	}
	return h.svc.Me(r.Context(), user), nil
}
