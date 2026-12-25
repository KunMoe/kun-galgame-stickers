package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"uuid"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/repository"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/problem"
)

// Handlers for the public developer-platform face. Two things separate them
// from the site's own handlers: the body is bare JSON rather than the house
// {code, message, data} envelope, and failures are RFC 9457 problem documents.
// Authentication is not among them -- the gateway terminates it, and by the
// time a request arrives here it has already been keyed, budgeted and metered.

const (
	faceDefaultLimit = 20
	faceMaxLimit     = 100
)

// faceResult translates a service error into a problem document. The service
// speaks the site's error codes because it is shared with the site.
func faceResult(out any, appErr *errors.AppError) (any, *problem.Problem) {
	if appErr != nil {
		return nil, problem.OfStatus(appErr.StatusCode, appErr.Message)
	}
	return out, nil
}

func invalid(name, reason, detail string) *problem.Problem {
	return problem.Param(problem.CodeInvalidParameter, name, reason, detail)
}

// faceLimit rejects rather than clamps, unlike the site's own handlers: a
// third party writing a paging loop needs to be told its page size was
// refused, where a browser just wants the biggest page it may have.
// LIMIT_TOO_LARGE is catalog's code for exactly this.
func faceLimit(q url.Values) (int, *problem.Problem) {
	raw := strings.TrimSpace(q.Get("limit"))
	if raw == "" {
		return faceDefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, invalid("limit", problem.ReasonInvalidFormat, "limit must be an integer")
	}
	if n < 1 {
		return 0, invalid("limit", problem.ReasonOutOfRange, "limit must be at least 1")
	}
	if n > faceMaxLimit {
		return 0, problem.Param(problem.CodeLimitTooLarge, "limit", problem.ReasonOutOfRange,
			"limit must be at most "+strconv.Itoa(faceMaxLimit)+"; the value is not clamped")
	}
	return n, nil
}

func faceCursor(q url.Values) (int, *problem.Problem) {
	raw := strings.TrimSpace(q.Get("cursor"))
	if raw == "" {
		return 0, nil
	}
	offset, ok := dto.ParseFaceCursor(raw)
	if !ok {
		return 0, problem.Param(problem.CodeInvalidCursor, "cursor", problem.ReasonInvalidFormat,
			"pass the next_cursor from a previous page of this collection")
	}
	return offset, nil
}

// facePage reads the three parameters every collection on the face shares.
func facePage(q url.Values) (dto.FacePage, *problem.Problem) {
	limit, bad := faceLimit(q)
	if bad != nil {
		return dto.FacePage{}, bad
	}
	offset, bad := faceCursor(q)
	if bad != nil {
		return dto.FacePage{}, bad
	}
	includeTotal, bad := faceBool(q, "include_total")
	if bad != nil {
		return dto.FacePage{}, bad
	}
	return dto.FacePage{Offset: offset, Limit: limit, IncludeTotal: includeTotal}, nil
}

// faceBool is a closed vocabulary, as catalog's flags are: absent means the
// default, and anything other than true or false is a client error rather than
// a silent false.
func faceBool(q url.Values, name string) (bool, *problem.Problem) {
	switch strings.TrimSpace(q.Get(name)) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	}
	return false, invalid(name, problem.ReasonInvalidFormat, name+" must be true or false")
}

// faceCatalogID parses a catalog id from the path. Route parameters are named
// as the spec names them, so the name that fails is the name a caller reads.
func faceCatalogID(r *http.Request, name string) (int64, *problem.Problem) {
	return parseCatalogID(name, r.PathValue(name))
}

// faceCatalogFilter is faceCatalogID for an optional query filter. It refuses
// a malformed value instead of dropping the filter, which would answer the
// unfiltered collection as though it were the filtered one.
func faceCatalogFilter(q url.Values, name string) (int64, *problem.Problem) {
	raw := q.Get(name)
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	return parseCatalogID(name, raw)
}

func parseCatalogID(name, raw string) (int64, *problem.Problem) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, invalid(name, problem.ReasonInvalidFormat, name+" must be a positive decimal id")
	}
	return id, nil
}

func faceUUID(r *http.Request, name string) (uuid.UUID, *problem.Problem) {
	id, appErr := uuidParam(r, name)
	if appErr != nil {
		return uuid.Nil(), invalid(name, problem.ReasonInvalidFormat, appErr.Message)
	}
	return id, nil
}

func faceSort(q url.Values) (string, *problem.Problem) {
	raw := strings.TrimSpace(q.Get("sort"))
	if raw != "" && raw != dto.SortNew && raw != dto.SortHot {
		return "", invalid("sort", problem.ReasonUnknownValue, "sort must be new or hot")
	}
	return sortOf(raw), nil
}

// faceRatingFilter turns the nsfw flag into this site's rating filter. Absent
// or false hides r18 packs, matching catalog's nsfw parameter exactly.
func faceRatingFilter(q url.Values) (string, *problem.Problem) {
	nsfw, bad := faceBool(q, "nsfw")
	if bad != nil {
		return "", bad
	}
	if nsfw {
		return dto.RatingFilterAll, nil
	}
	return dto.RatingFilterSFW, nil
}

func (h *Handler) FaceListPacks(r *http.Request) (any, *problem.Problem) {
	work, bad := faceCatalogFilter(r.URL.Query(), "work")
	if bad != nil {
		return nil, bad
	}
	return h.faceListPacks(r, work)
}

// faceListPacks is shared by /packs and /works/{work_id}/packs, which differ
// only in where the work filter comes from.
func (h *Handler) faceListPacks(r *http.Request, work int64) (any, *problem.Problem) {
	q := r.URL.Query()
	page, bad := facePage(q)
	if bad != nil {
		return nil, bad
	}
	sort, bad := faceSort(q)
	if bad != nil {
		return nil, bad
	}
	rating, bad := faceRatingFilter(q)
	if bad != nil {
		return nil, bad
	}
	official, bad := faceBool(q, "official")
	if bad != nil {
		return nil, bad
	}
	linked, bad := faceBool(q, "linked")
	if bad != nil {
		return nil, bad
	}

	return faceResult(h.svc.FaceListPacks(r.Context(), dto.ListQuery{
		Sort:             sort,
		Search:           searchQuery(q),
		Tag:              repository.Slugify(q.Get("tag")),
		Rating:           rating,
		OfficialOnly:     official,
		LinkedOnly:       linked,
		AnyCatalogWorkID: work,
	}, page))
}

func (h *Handler) FaceGetPack(r *http.Request) (any, *problem.Problem) {
	id, bad := faceUUID(r, "pack_id")
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceGetPack(r.Context(), id))
}

func (h *Handler) FaceGetSticker(r *http.Request) (any, *problem.Problem) {
	id, bad := faceUUID(r, "sticker_id")
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceGetSticker(r.Context(), id))
}

func (h *Handler) FaceListCharacters(r *http.Request) (any, *problem.Problem) {
	q := r.URL.Query()
	page, bad := facePage(q)
	if bad != nil {
		return nil, bad
	}
	work, bad := faceCatalogFilter(q, "work")
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceCharacters(r.Context(), searchQuery(q), work, page))
}

func (h *Handler) FaceGetCharacter(r *http.Request) (any, *problem.Problem) {
	id, bad := faceCatalogID(r, "character_id")
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceCharacter(r.Context(), id))
}

func (h *Handler) FaceCharacterStickers(r *http.Request) (any, *problem.Problem) {
	id, bad := faceCatalogID(r, "character_id")
	if bad != nil {
		return nil, bad
	}
	page, bad := facePage(r.URL.Query())
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceCharacterStickers(r.Context(), id, page))
}

func (h *Handler) FaceListWorks(r *http.Request) (any, *problem.Problem) {
	q := r.URL.Query()
	page, bad := facePage(q)
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceWorks(r.Context(), searchQuery(q), page))
}

// FaceWorkPacks is /packs?work= under the path a caller holding a catalog work
// id reaches for. "About this work" means the pack declares it or holds a
// sticker of it -- the same relation the work index counts.
func (h *Handler) FaceWorkPacks(r *http.Request) (any, *problem.Problem) {
	id, bad := faceCatalogID(r, "work_id")
	if bad != nil {
		return nil, bad
	}
	return h.faceListPacks(r, id)
}

func (h *Handler) FaceListTags(r *http.Request) (any, *problem.Problem) {
	page, bad := facePage(r.URL.Query())
	if bad != nil {
		return nil, bad
	}
	return faceResult(h.svc.FaceTags(r.Context(), page))
}
