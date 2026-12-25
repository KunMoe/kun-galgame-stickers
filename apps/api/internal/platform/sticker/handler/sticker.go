package handler

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/service"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/request"
	"kun-galgame-sticker-api/pkg/response"
)

func (h *Handler) GetSticker(r *http.Request) (any, *errors.AppError) {
	id, appErr := uuidParam(r, "stickerId")
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.GetSticker(r.Context(), id, viewer(r))
}

func (h *Handler) DownloadSticker(w http.ResponseWriter, r *http.Request) {
	id, appErr := uuidParam(r, "stickerId")
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	sticker, appErr := h.svc.StickerForDownload(r.Context(), id, viewer(r))
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	body, size, appErr := h.svc.OpenImage(r.Context(), sticker.ImageHash)
	if appErr != nil {
		response.Error(w, appErr)
		return
	}
	defer body.Close()
	h.svc.BumpDownload(r.Context(), sticker.PackID)

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.webp"`, sticker.ID))
	if size > 0 {
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	}
	if _, err := io.Copy(w, body); err != nil {
		slog.Warn("sticker download", "sticker", sticker.ID, "error", err)
	}
}

func (h *Handler) UploadImage(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	// FormFile keeps up to 32 MiB in memory, which is above the server's body
	// limit, so an upload never touches the container's disk.
	file, header, err := r.FormFile("file")
	if err != nil {
		if request.TooLarge(err) {
			return nil, errors.ErrFileTooLarge(service.MaxUploadBytes)
		}
		return nil, errors.ErrInvalidParams("a multipart file field is required")
	}
	defer file.Close()
	return h.svc.UploadImage(r.Context(), packID, viewer(r), header.Filename, file, header.Size)
}

func (h *Handler) AddSticker(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.CreateStickerRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.AddSticker(r.Context(), packID, viewer(r), req)
}

func (h *Handler) PatchSticker(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	stickerID, appErr := uuidParam(r, "stickerId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.PatchStickerRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return h.svc.PatchSticker(r.Context(), packID, stickerID, viewer(r), req)
}

func (h *Handler) DeleteSticker(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	stickerID, appErr := uuidParam(r, "stickerId")
	if appErr != nil {
		return nil, appErr
	}
	return nil, h.svc.DeleteSticker(r.Context(), packID, stickerID, viewer(r))
}

func (h *Handler) ReorderStickers(r *http.Request) (any, *errors.AppError) {
	packID, appErr := uuidParam(r, "packId")
	if appErr != nil {
		return nil, appErr
	}
	req, appErr := request.JSON[dto.ReorderRequest](r)
	if appErr != nil {
		return nil, appErr
	}
	return nil, h.svc.Reorder(r.Context(), packID, viewer(r), req.StickerIDs)
}
