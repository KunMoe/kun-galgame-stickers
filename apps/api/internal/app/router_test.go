package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kun-galgame-sticker-api/internal/middleware"
	identityhandler "kun-galgame-sticker-api/internal/platform/identity/handler"
	"kun-galgame-sticker-api/internal/platform/identity/oauth"
	identityservice "kun-galgame-sticker-api/internal/platform/identity/service"
	stickerhandler "kun-galgame-sticker-api/internal/platform/sticker/handler"
	"kun-galgame-sticker-api/pkg/config"
	"kun-galgame-sticker-api/pkg/problem"
	"kun-galgame-sticker-api/pkg/userclient"
)

// testRouter has no service behind it: it answers for everything the edge
// decides on its own. Building it also proves the patterns do not conflict.
func testRouter(t *testing.T) http.Handler {
	t.Helper()
	auth := identityservice.New(oauth.NewClient(config.OAuthConfig{}), userclient.New(userclient.Config{}))
	session, err := middleware.NewSession(auth, "secret", true)
	if err != nil {
		t.Fatal(err)
	}
	router, err := newRouter(stickerhandler.New(nil), identityhandler.New(auth, session), session,
		config.CORSConfig{AllowOrigins: "http://127.0.0.1:5173, https://sticker.kungal.com"})
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func send(t *testing.T, method, path string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for name, value := range header {
		req.Header.Set(name, value)
	}
	res := httptest.NewRecorder()
	testRouter(t).ServeHTTP(res, req)
	return res
}

func TestSiteRefusesInTheHouseEnvelope(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status, code int
		allow        string
	}{
		{"GET", "/api/v1/nowhere", 404, 233, ""},
		{"GET", "/", 404, 233, ""},
		{"DELETE", "/api/v1/packs", 405, 233, "GET, HEAD"},
		{"GET", "/api/v1/me/packs", 401, 205, ""},
		{"POST", "/api/v1/me/packs", 401, 205, ""},
		{"GET", "/api/v1/packs/not-a-uuid", 400, 90012, ""},
		{"GET", "/api/v1/users/0/packs", 400, 90012, ""},
	} {
		res := send(t, tc.method, tc.path, nil)
		var body map[string]json.RawMessage
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Errorf("%s %s: %v in %q", tc.method, tc.path, err, res.Body)
			continue
		}
		var code int
		_ = json.Unmarshal(body["code"], &code)
		if res.Code != tc.status || code != tc.code || string(body["data"]) != "null" {
			t.Errorf("%s %s = %d %s, want %d with code %d", tc.method, tc.path, res.Code, res.Body, tc.status, tc.code)
		}
		if got := res.Header().Get("Allow"); got != tc.allow {
			t.Errorf("%s %s: Allow = %q, want %q", tc.method, tc.path, got, tc.allow)
		}
		if got := res.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s %s: Cache-Control = %q, a failure must not be cached", tc.method, tc.path, got)
		}
	}
}

func TestFaceRefusesWithProblemDocuments(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
		code         string
	}{
		{"GET", "/v2/sticker", 404, problem.CodeNotFound},
		{"GET", "/v2/sticker/nowhere", 404, problem.CodeNotFound},
		{"POST", "/v2/sticker/packs", 405, problem.CodeMethodNotAllowed},
		{"GET", "/v2/sticker/packs/nope?a=1", 400, problem.CodeInvalidParameter},
	} {
		res := send(t, tc.method, tc.path, nil)
		var doc problem.Problem
		if err := json.Unmarshal(res.Body.Bytes(), &doc); err != nil {
			t.Errorf("%s %s: %v in %q", tc.method, tc.path, err, res.Body)
			continue
		}
		if res.Code != tc.status || doc.Code != tc.code || doc.Instance != tc.path ||
			res.Header().Get("Content-Type") != problem.ContentType || res.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s = %d %+v %v", tc.method, tc.path, res.Code, doc, res.Header())
		}
	}
}

func TestCORS(t *testing.T) {
	preflight := func(path, origin, method string) http.Header {
		return send(t, http.MethodOptions, path, map[string]string{
			"Origin": origin, "Access-Control-Request-Method": method,
			"Access-Control-Request-Headers": "content-type",
		}).Header()
	}

	allowed := preflight("/api/v1/me/packs", "https://sticker.kungal.com", "PATCH")
	if allowed.Get("Access-Control-Allow-Origin") != "https://sticker.kungal.com" ||
		allowed.Get("Access-Control-Allow-Credentials") != "true" ||
		!strings.Contains(allowed.Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Errorf("site preflight = %v", allowed)
	}
	if got := preflight("/api/v1/me/packs", "https://evil.example", "PATCH").Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("a foreign origin was allowed: %q", got)
	}

	face := send(t, http.MethodGet, "/v2/sticker/nowhere", map[string]string{"Origin": "https://anyone.example"}).Header()
	if face.Get("Access-Control-Allow-Origin") != "*" || face.Get("Access-Control-Allow-Credentials") != "" ||
		!strings.Contains(strings.ToLower(face.Get("Access-Control-Expose-Headers")), "etag") {
		t.Errorf("face CORS = %v, want any origin and no credentials", face)
	}
}
