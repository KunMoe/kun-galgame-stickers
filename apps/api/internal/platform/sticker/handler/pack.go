package handler

import (
	"fmt"
	"log/slog"
	"net/http"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/request"
	"kun-galgame-sticker-api/pkg/response"
)

func (h *Handler) ListPacks(r *http.Request) (any, *errors.AppError) {
	return h.svc.List(r.Context(), listQuery(r), viewer(r))
}

func (h *Handler) ListUserPacks(r *http.Request) (any, *errors.AppError) {
	uid, appErr := idParam(r, "uid")
	if appErr != nil {
		return nil, appErr
	}
	query := listQuery(r)
	query.OwnerUID = int(uid)
	return h.svc.List(r.Context(), query, viewer(r))
}

func (h *Handler) ListMyPacks(r *http.Request) (any, *errors.AppError) {
	v := viewer(r)
	query := listQuery(r)
	query.OwnerUID = v.UID
	query.Sort = dto.SortUpdated
	query.Rating = dto.RatingFilterAll
	return h.svc.List(r.Context(), query, v)
}

func (h *Handler) GetPack(r *http.Request) (any, *errors.AppError) {
	id, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.Get(r.Context(), id, viewer(r))
}

func (h *Handler) CreatePack(r *http.Request) (any, *errors.AppError) {
	req, appErr := request.JSON[dto.CreatePackRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.CreatePack(r.Context(), viewer(r), req)
}

func (h *Handler) PatchPack(r *http.Request) (any, *errors.AppError) {
	id, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.PatchPackRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.PatchPack(r.Context(), id, viewer(r), req)
}

func (h *Handler) DeletePack(r *http.Request) (any, *errors.AppError) {
	id, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	return nil, h.svc.DeletePack(r.Context(), id, viewer(r))
}

func (h *Handler) Publish(r *http.Request) (any, *errors.AppError) { return h.setPublished(r, true) }

func (h *Handler) Unpublish(r *http.Request) (any, *errors.AppError) {
	return h.setPublished(r, false)
}

func (h *Handler) setPublished(r *http.Request, publish bool) (any, *errors.AppError) {
	id, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.SetPublished(r.Context(), id, viewer(r), publish)
}

func (h *Handler) DownloadPack(w http.ResponseWriter, r *http.Request) {
	id, appErr := uuidParam(r, "packId")
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	pack, stickers, appErr := h.svc.PackForDownload(r.Context(), id, viewer(r))
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	h.svc.BumpDownload(r.Context(), pack.ID)

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="pack-%s.zip"`, pack.ID))
	if err := h.svc.WriteZip(r.Context(), w, stickers); err != nil {
		slog.Error("pack zip", "pack", pack.ID, "error", err)
	}
}

func (h *Handler) ListTags(r *http.Request) (any, *errors.AppError) {
	return h.svc.PopularTags(r.Context(), maxTagsShown)
}

// AvatarPool serves the ecosystem-wide default-avatar manifest. Public and
// unauthenticated on purpose: it is a list of URLs that are already public,
// and the sites that consume it fetch it from their own servers at boot, not
// from a browser.
func (h *Handler) AvatarPool(r *http.Request) (any, *errors.AppError) {
	return h.svc.AvatarPool(r.Context())
}

// EditorPacks serves the sticker-picker payload other sites' editors render.
// Public and unauthenticated for the same reason as AvatarPool: it lists
// images that are already public, and the consuming sites fetch it from their
// own servers.
func (h *Handler) EditorPacks(r *http.Request) (any, *errors.AppError) {
	return h.svc.EditorPacks(r.Context())
}
