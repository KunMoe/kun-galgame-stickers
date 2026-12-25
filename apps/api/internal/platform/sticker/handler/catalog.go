package handler

import (
	"net/http"

	"kun-galgame-sticker-api/pkg/errors"
)

// SearchCatalogWorks and CatalogWorkRoster relay the two catalog reads the
// editor needs. They are relays, not proxies: the browser sends a query, this
// site sends its application key, and only the fields the picker renders come
// back.
func (h *Handler) SearchCatalogWorks(r *http.Request) (any, *errors.AppError) {
	works, appErr := h.svc.SearchWorks(r.Context(), searchQuery(r.URL.Query()))
	return map[string]any{"works": works}, appErr
}

func (h *Handler) CatalogWorkRoster(r *http.Request) (any, *errors.AppError) {
	workID := positiveID(r.PathValue("workId"))
	if workID == 0 {
		return nil, errors.ErrInvalidParams("workId must be a catalog id")
	}
	characters, appErr := h.svc.WorkRoster(r.Context(), workID)
	return map[string]any{"characters": characters}, appErr
}

// Search reads only published packs.
func (h *Handler) Search(r *http.Request) (any, *errors.AppError) {
	return h.svc.QuickSearch(r.Context(), searchQuery(r.URL.Query()))
}

func (h *Handler) GetCharacter(r *http.Request) (any, *errors.AppError) {
	characterID := positiveID(r.PathValue("characterId"))
	if characterID == 0 {
		return nil, errors.ErrInvalidParams("characterId must be a catalog id")
	}
	return h.svc.CharacterPage(r.Context(), characterID, viewer(r))
}
