package handler

import (
	"net/http"
	"strings"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/request"
)

func (h *Handler) ListNotifications(r *http.Request) (any, *errors.AppError) {
	return h.svc.Notifications(r.Context(), viewer(r), strings.TrimSpace(r.URL.Query().Get("cursor")))
}

func (h *Handler) UnreadNotificationCount(r *http.Request) (any, *errors.AppError) {
	return h.svc.UnreadNotificationCount(r.Context(), viewer(r))
}

func (h *Handler) MarkNotificationsRead(r *http.Request) (any, *errors.AppError) {
	req, appErr := request.JSON[dto.NotificationReadRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.MarkNotificationsRead(r.Context(), viewer(r), req.IDs, req.All)
}
