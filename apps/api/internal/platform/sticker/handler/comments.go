package handler

import (
	"net/http"
	"strings"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/request"
)

// Comment and thread ids are community's, not this site's.
const (
	commentIDParam = "commentId"
	threadIDParam  = "threadId"
)

func (h *Handler) ListComments(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	after := strings.TrimSpace(r.URL.Query().Get("after"))
	return h.svc.PackComments(r.Context(), packID, after, viewer(r))
}

func (h *Handler) AddComment(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.AddComment(r.Context(), packID, viewer(r), req.Body, req.ReplyTo)
}

func (h *Handler) PatchComment(r *http.Request) (any, *errors.AppError) {
	postID, appErr := idParam(r, commentIDParam)
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.EditComment(r.Context(), postID, viewer(r), req.Body)
}

func (h *Handler) DeleteComment(r *http.Request) (any, *errors.AppError) {
	postID, appErr := idParam(r, commentIDParam)
	if appErr != nil {
		return nil, appErr
	}
	return flag{"deleted": true}, h.svc.DeleteComment(r.Context(), postID, viewer(r))
}

func (h *Handler) ToggleCommentLike(r *http.Request) (any, *errors.AppError) {
	postID, appErr := idParam(r, commentIDParam)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.ToggleCommentLike(r.Context(), postID, viewer(r))
}

func (h *Handler) FlagComment(r *http.Request) (any, *errors.AppError) {
	postID, appErr := idParam(r, commentIDParam)
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentFlagRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return flag{"reported": true}, h.svc.FlagComment(r.Context(), postID, viewer(r), req.Reason, req.Note)
}

// The read receipt and the thread subscription are addressed by community's
// thread id rather than by a pack, because that is what the reader already
// holds: the comment page hands out thread_id, and turning a pack back into a
// thread would cost an upstream round trip to learn something the client
// knows. Following a pack with no thread yet is the one exception, and it is
// routed by the pack.
func (h *Handler) MarkCommentsRead(r *http.Request) (any, *errors.AppError) {
	threadID, appErr := idParam(r, threadIDParam)
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentReadRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.MarkCommentsRead(r.Context(), threadID, req.PostNumber, viewer(r))
}

func (h *Handler) SetCommentNotification(r *http.Request) (any, *errors.AppError) {
	threadID, appErr := idParam(r, threadIDParam)
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentNotificationRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.SetCommentNotification(r.Context(), threadID, req.Level, viewer(r))
}

func (h *Handler) SetPackCommentNotification(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CommentNotificationRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.SetPackCommentNotification(r.Context(), packID, req.Level, viewer(r))
}

func (h *Handler) LatestComments(r *http.Request) (any, *errors.AppError) {
	return h.svc.LatestComments(r.Context(), strings.TrimSpace(r.URL.Query().Get("cursor")))
}

func (h *Handler) SearchComments(r *http.Request) (any, *errors.AppError) {
	q := r.URL.Query()
	return h.svc.SearchComments(r.Context(), q.Get("q"), strings.TrimSpace(q.Get("cursor")))
}
