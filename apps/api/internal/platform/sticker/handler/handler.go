// Package handler is the sticker domain's HTTP edge. An endpoint reads the
// request and returns its result; response.Handle (or problem.Handle, on the
// public face) is what writes it. Only the two downloads write for themselves,
// because they stream.
package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"uuid"

	"kun-galgame-sticker-api/internal/middleware"
	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/repository"
	"kun-galgame-sticker-api/internal/platform/sticker/service"
	"kun-galgame-sticker-api/pkg/errors"
)

const (
	defaultLimit = 24
	maxLimit     = 50
	maxSearchLen = 100
	maxTagsShown = 40
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

// flag is the body of a write that has nothing to return but its success.
type flag map[string]bool

func viewer(r *http.Request) service.Viewer {
	user := middleware.CurrentUser(r.Context())
	if user == nil {
		return service.Viewer{}
	}
	return service.Viewer{UID: user.ID, Sub: user.Sub, Roles: user.Roles}
}

func uuidParam(r *http.Request, name string) (uuid.UUID, *errors.AppError) {
	id, err := uuid.Parse(strings.TrimSpace(r.PathValue(name)))
	if err != nil || id == uuid.Nil() {
		return uuid.Nil(), errors.ErrInvalidParams(name + " must be a uuid")
	}
	return id, nil
}

// idParam reads an upstream service's id: a plain positive integer.
func idParam(r *http.Request, name string) (int64, *errors.AppError) {
	id := positiveID(r.PathValue(name))
	if id == 0 {
		return 0, errors.ErrInvalidParams(name + " must be a positive integer")
	}
	return id, nil
}

// listQuery clamps instead of rejecting: a browser that asks for limit=5000
// gets the biggest page it is allowed, not a 400 it cannot act on.
func listQuery(r *http.Request) dto.ListQuery {
	q := r.URL.Query()
	page := clamp(q.Get("page"), 1, 1, 10000)
	limit := clamp(q.Get("limit"), defaultLimit, 1, maxLimit)
	return dto.ListQuery{
		Offset:        (page - 1) * limit,
		Limit:         limit,
		Sort:          sortOf(q.Get("sort")),
		Search:        searchQuery(q),
		Tag:           repository.Slugify(q.Get("tag")),
		Rating:        ratingOf(q.Get("rating")),
		OfficialOnly:  isTrue(q.Get("official")),
		LinkedOnly:    isTrue(q.Get("linked")),
		CatalogWorkID: positiveID(q.Get("work")),
	}
}

func searchQuery(q url.Values) string {
	value := strings.TrimSpace(q.Get("q"))
	if runes := []rune(value); len(runes) > maxSearchLen {
		return string(runes[:maxSearchLen])
	}
	return value
}

func sortOf(raw string) string {
	if raw == dto.SortHot {
		return dto.SortHot
	}
	return dto.SortNew
}

func ratingOf(raw string) string {
	if raw == dto.RatingFilterAll {
		return dto.RatingFilterAll
	}
	return dto.RatingFilterSFW
}

func isTrue(raw string) bool { return raw == "1" || raw == "true" }

// positiveID parses a decimal id. Zero is the documented "no link", so it
// doubles as the answer for anything that is not an id.
func positiveID(raw string) int64 {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func clamp(raw string, fallback, low, high int) int {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return min(max(n, low), high)
}
