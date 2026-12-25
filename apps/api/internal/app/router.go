package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"kun-galgame-sticker-api/internal/middleware"
	identityhandler "kun-galgame-sticker-api/internal/platform/identity/handler"
	stickerhandler "kun-galgame-sticker-api/internal/platform/sticker/handler"
	"kun-galgame-sticker-api/pkg/config"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/response"

	"github.com/jub0bs/cors"
)

const (
	// maxBodyBytes is above the 10 MiB an image may be, so an image slightly
	// over that is refused by name rather than by the connection closing.
	maxBodyBytes = 12 << 20

	// writeDeadline bounds a write that outlives its caller. The slowest one
	// makes two catalog lookups of eight seconds each.
	writeDeadline = time.Minute

	listCache = "public, max-age=60"

	// poolCache is deliberately not listCache with another number: the two
	// differ by three orders of magnitude and writing them apart keeps anyone
	// from "tidying" the pool onto the 60s window that suits a content list.
	poolCache = "public, max-age=3600, s-maxage=86400, stale-while-revalidate=604800"
)

// newRouter mounts the two APIs this service answers: the site's own, and the
// public developer-platform face (see face.go). They share handlers' services
// and nothing else -- each has its own CORS policy and error language, down to
// what an unrouted path says.
func newRouter(
	h *stickerhandler.Handler,
	auth *identityhandler.AuthHandler,
	session *middleware.Session,
	corsCfg config.CORSConfig,
) (http.Handler, error) {
	site, err := newSite(h, auth, session, corsCfg)
	if err != nil {
		return nil, err
	}
	face, err := newFace(h)
	if err != nil {
		return nil, err
	}
	root := http.NewServeMux()
	root.Handle("/", site)
	root.Handle(facePrefix, face)
	root.Handle(facePrefix+"/", face)
	return http.MaxBytesHandler(root, maxBodyBytes), nil
}

func newSite(
	h *stickerhandler.Handler,
	auth *identityhandler.AuthHandler,
	session *middleware.Session,
	corsCfg config.CORSConfig,
) (http.Handler, error) {
	origins := strings.Split(corsCfg.AllowOrigins, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	corsMW, err := cors.NewMiddleware(cors.Config{
		Origins:      origins,
		Credentialed: true,
		Methods: []string{
			http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		},
		RequestHeaders:  []string{"Content-Type", "Accept", "Authorization"},
		MaxAgeInSeconds: 86400,
	})
	if err != nil {
		return nil, fmt.Errorf("site cors: %w", err)
	}

	// The limiters are shared: every route in a group spends the same budget.
	readLimit := middleware.LimitByIP(300)
	writeLimit := middleware.LimitByUser(120)
	uploadLimit := middleware.LimitByUser(60)

	var (
		// Fully public, viewer-independent, and therefore cacheable.
		cached = middleware.Chain(readLimit, middleware.Header("Cache-Control", listCache), middleware.ETag)
		pooled = middleware.Chain(readLimit, middleware.Header("Cache-Control", poolCache), middleware.ETag)
		// Public, and the same for everyone, but too live to cache.
		open = middleware.Chain(readLimit)
		// Public, but an author also sees their own drafts here.
		viewed = middleware.Chain(readLimit, session.Optional)
		// A signed-in reader's own things.
		own = middleware.Chain(session.Require, readLimit)
		// Every write. Detach is last so that it covers the handler alone.
		write = middleware.Chain(session.Require, writeLimit, middleware.Detach(writeDeadline))
		// One upstream request per call, so a smaller budget.
		relay = middleware.Chain(session.Require, uploadLimit)
	)

	mux := http.NewServeMux()
	handle := func(pattern string, chain middleware.Middleware, endpoint http.HandlerFunc) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.Handle(method+" /api/v1"+path, chain(endpoint))
	}
	json := response.Handle

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		response.Bare(w, map[string]bool{"ok": true})
	})

	handle("GET /packs", cached, json(h.ListPacks))
	handle("GET /tags", cached, json(h.ListTags))

	// The ecosystem's default-avatar manifest. Its cache window is an order of
	// magnitude longer than the lists' because the pool changes by hand,
	// perhaps twice a year, while the packs list changes whenever anyone
	// publishes. stale-while-revalidate is the load-bearing part: if this
	// service is down, every consuming site keeps serving avatars from a week
	// old copy instead of falling back.
	handle("GET /avatar-pool", pooled, json(h.AvatarPool))

	// The sticker-picker payload other sites' editors render, in one response
	// rather than the face's list-then-fetch-each: a picker needs every
	// sticker of every pack at once, and 1+N round trips to build one panel is
	// what made every consumer hardcode the URLs in the first place.
	handle("GET /editor-packs", pooled, json(h.EditorPacks))

	handle("GET /packs/{packId}", viewed, json(h.GetPack))
	handle("GET /packs/{packId}/download", viewed, h.DownloadPack)
	handle("GET /stickers/{stickerId}", viewed, json(h.GetSticker))
	handle("GET /stickers/{stickerId}/download", viewed, h.DownloadSticker)
	handle("GET /users/{uid}/packs", viewed, json(h.ListUserPacks))
	handle("GET /characters/{characterId}", viewed, json(h.GetCharacter))
	handle("GET /search", open, json(h.Search))

	// Comments hang off the pack, because that is how they are addressed
	// upstream -- there is no thread id stored here to route by.
	handle("GET /packs/{packId}/comments", viewed, json(h.ListComments))
	handle("POST /packs/{packId}/comments", write, json(h.AddComment))
	handle("POST /packs/{packId}/comments/notification", write, json(h.SetPackCommentNotification))
	handle("PATCH /comments/{commentId}", write, json(h.PatchComment))
	handle("DELETE /comments/{commentId}", write, json(h.DeleteComment))
	handle("POST /comments/{commentId}/like", write, json(h.ToggleCommentLike))
	handle("POST /comments/{commentId}/report", write, json(h.FlagComment))

	// Site-wide comment reads. They are not cacheable: the feed changes with
	// every comment anywhere, and the search lane is a round trip to community.
	handle("GET /comments/latest", open, json(h.LatestComments))
	handle("GET /comments/search", open, json(h.SearchComments))

	// Read receipt and thread subscription. A read receipt is a write on
	// purpose: a GET that marks a thread read cannot be prefetched or retried
	// safely.
	handle("POST /comments/threads/{threadId}/read", write, json(h.MarkCommentsRead))
	handle("POST /comments/threads/{threadId}/notification", write, json(h.SetCommentNotification))

	// Notifications. community writes the rows and this site only reads and
	// acknowledges them; the count is its own route because the header asks on
	// every page and it needs neither packs nor users.
	handle("GET /me/notifications", own, json(h.ListNotifications))
	handle("GET /me/notifications/unread-count", own, json(h.UnreadNotificationCount))
	handle("POST /me/notifications/read", write, json(h.MarkNotificationsRead))

	// The catalog pickers sit behind auth: the application key must never
	// reach a browser, and only an author composing a pack needs them.
	handle("GET /catalog/works", relay, json(h.SearchCatalogWorks))
	handle("GET /catalog/works/{workId}/characters", relay, json(h.CatalogWorkRoster))

	handle("POST /auth/oauth/callback", writeLimit, auth.Callback)
	handle("POST /auth/logout", middleware.Chain(), auth.Logout)
	handle("GET /auth/me", session.Optional, json(auth.Me))

	handle("GET /me/packs", session.Require, json(h.ListMyPacks))
	handle("POST /me/packs", write, json(h.CreatePack))
	handle("PATCH /me/packs/{packId}", write, json(h.PatchPack))
	handle("DELETE /me/packs/{packId}", write, json(h.DeletePack))
	handle("POST /me/packs/{packId}/publish", write, json(h.Publish))
	handle("POST /me/packs/{packId}/unpublish", write, json(h.Unpublish))
	handle("POST /me/packs/{packId}/images", relay, json(h.UploadImage))
	handle("POST /me/packs/{packId}/stickers", write, json(h.AddSticker))
	handle("PATCH /me/packs/{packId}/stickers/{stickerId}", write, json(h.PatchSticker))
	handle("DELETE /me/packs/{packId}/stickers/{stickerId}", write, json(h.DeleteSticker))
	handle("PUT /me/packs/{packId}/stickers/order", write, json(h.ReorderStickers))

	return middleware.Chain(middleware.Recover(refuseSite), corsMW.Wrap)(withRefusals(mux, refuseSite)), nil
}

func refuseSite(w http.ResponseWriter, _ *http.Request, status int) {
	response.Error(w, errors.New(errors.CodeBiz, http.StatusText(status), status))
}

// withRefusals answers in the API's own error language where ServeMux would
// say "404 page not found" in plain text. The mux is still the one deciding
// between a 404 and a 405, and which methods Allow lists.
func withRefusals(mux *http.ServeMux, refuse func(http.ResponseWriter, *http.Request, int)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallback, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		verdict := discardedResponse{header: http.Header{}}
		fallback.ServeHTTP(&verdict, r)
		if verdict.status < http.StatusBadRequest {
			// A redirect to the path's canonical spelling.
			fallback.ServeHTTP(w, r)
			return
		}
		if allow := verdict.header.Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow)
		}
		refuse(w, r, verdict.status)
	})
}

type discardedResponse struct {
	header http.Header
	status int
}

func (d *discardedResponse) Header() http.Header         { return d.header }
func (d *discardedResponse) WriteHeader(status int)      { d.status = status }
func (d *discardedResponse) Write(p []byte) (int, error) { return len(p), nil }
