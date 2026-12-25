package app

import (
	"fmt"
	"net/http"

	"kun-galgame-sticker-api/internal/middleware"
	stickerhandler "kun-galgame-sticker-api/internal/platform/sticker/handler"
	"kun-galgame-sticker-api/pkg/problem"

	"github.com/jub0bs/cors"
)

// The public developer-platform face (NextMoe doc 08 §16, face name `sticker`).
//
// The gateway terminates authentication: Traefik runs ForwardAuth against
// oauth's /internal/devapi/forward-auth?face=sticker, which validates the
// nmk_ key, applies the key's rate and quota budget and meters the admitted
// request. Nothing reaches these routes unkeyed from the public internet, and
// the three X-NextMoe-* headers Traefik sets are the only trustworthy
// statement of who is calling. This service reads none of them -- every answer
// here is the same for every caller.
//
// There is deliberately no scope. The face shipped on 2026-09-08 behind a
// `sticker:read` scope and lost it the same day (infra PR #168): a free
// read-only B-tier face admits any valid key, because the gate's job here is
// identity, metering and rate limits, not authorization. The constant is gone
// from infra's vocabulary, so a key can no longer be minted holding it.
//
// Traefik does not rewrite the path, so the routes must be mounted on the
// public prefix verbatim.

// facePrefix is that public prefix. §16.2 first charted the downstream faces
// onto `/v1/<site>/*`, written while /v1 was the live public namespace; wave R3
// retired /v1 wholesale on 2026-08-27, and infra re-ruled the faces onto /v2 --
// where every live namespace already sits -- rather than open a new face on a
// prefix whose every sibling answers 410.
const facePrefix = "/v2/sticker"

// faceCache matches catalog /v2's public lane verbatim. Every response here is
// viewer-independent, so a shared cache is correct; the cost is that a request
// Cloudflare answers is a request the platform never meters. A problem
// document overrides it with no-store (see problem.Write).
const faceCache = "public, max-age=300, s-maxage=1800, stale-while-revalidate=3600"

// newFace mounts the read face. There is no local rate limiter: the gateway
// already holds each key's budget, and a caller here is an application, whose
// address says nothing about how many readers are behind it.
func newFace(h *stickerhandler.Handler) (http.Handler, error) {
	// Deliberately not the site's CORS. The site allows one origin and sends
	// credentials; the face is a public read API with no cookies, so it allows
	// any origin and no credentials. Preflight is answered here for
	// completeness, though a browser cannot get one past the gateway: an
	// OPTIONS request carries no API key, so ForwardAuth refuses it before it
	// arrives.
	corsMW, err := cors.NewMiddleware(cors.Config{
		Origins:        []string{"*"},
		Methods:        []string{http.MethodGet},
		RequestHeaders: []string{"X-API-Key", "Authorization", "Accept", "If-None-Match"},
		ResponseHeaders: []string{
			"ETag", "X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset",
			"X-Quota-Limit", "X-Quota-Remaining", "Retry-After",
		},
		MaxAgeInSeconds: 86400,
	})
	if err != nil {
		return nil, fmt.Errorf("face cors: %w", err)
	}

	mux := http.NewServeMux()
	// Parameters carry the spec's names, which is what a problem document's
	// errors[0].parameter reports back.
	handle := func(path string, endpoint func(*http.Request) (any, *problem.Problem)) {
		mux.Handle("GET "+facePrefix+path, problem.Handle(endpoint))
	}
	handle("/packs", h.FaceListPacks)
	handle("/packs/{pack_id}", h.FaceGetPack)
	handle("/stickers/{sticker_id}", h.FaceGetSticker)
	handle("/characters", h.FaceListCharacters)
	handle("/characters/{character_id}", h.FaceGetCharacter)
	handle("/characters/{character_id}/stickers", h.FaceCharacterStickers)
	handle("/works", h.FaceListWorks)
	handle("/works/{work_id}/packs", h.FaceWorkPacks)
	handle("/tags", h.FaceListTags)

	return middleware.Chain(
		middleware.Recover(refuseFace),
		corsMW.Wrap,
		middleware.Header("Cache-Control", faceCache),
		middleware.Header("Vary", "Accept-Encoding, Origin"),
		middleware.ETag,
	)(withRefusals(mux, refuseFace)), nil
}

func refuseFace(w http.ResponseWriter, r *http.Request, status int) {
	problem.Write(w, r, problem.OfStatus(status, http.StatusText(status)))
}
