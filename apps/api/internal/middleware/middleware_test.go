package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func get(h http.Handler, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for name, values := range header {
		req.Header[name] = values
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func TestChainRunsInReadingOrder(t *testing.T) {
	var got string
	mark := func(name string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got += name
				next.ServeHTTP(w, r)
			})
		}
	}
	get(Chain(mark("a"), mark("b"))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { got += "h" })), nil)
	if got != "abh" {
		t.Errorf("order = %q, want abh", got)
	}
}

func TestETagRevalidates(t *testing.T) {
	h := Chain(Header("Cache-Control", "public"), ETag)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true}`)
	}))

	first := get(h, nil)
	tag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || first.Body.String() != `{"ok":true}` || tag == "" {
		t.Fatalf("first = %d %q etag %q", first.Code, first.Body, tag)
	}
	for _, match := range []string{tag, "W/" + tag, `"other", ` + tag} {
		again := get(h, http.Header{"If-None-Match": {match}})
		if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Errorf("If-None-Match %s = %d with %d bytes, want an empty 304", match, again.Code, again.Body.Len())
		}
		if again.Header().Get("ETag") != tag || again.Header().Get("Cache-Control") != "public" {
			t.Errorf("304 headers = %v, want the validator and the cache policy", again.Header())
		}
	}
	if other := get(h, http.Header{"If-None-Match": {`"other"`}}); other.Code != http.StatusOK {
		t.Errorf("a stale tag = %d, want 200", other.Code)
	}
}

func TestETagLeavesFailuresAlone(t *testing.T) {
	res := get(ETag(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, "gone")
	})), nil)
	if res.Code != http.StatusNotFound || res.Body.String() != "gone" || res.Header().Get("ETag") != "" {
		t.Errorf("got %d %q etag %q", res.Code, res.Body, res.Header().Get("ETag"))
	}
}

func TestDetachOutlivesTheCaller(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	Detach(time.Minute)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if err := r.Context().Err(); err != nil {
			t.Errorf("the write was cancelled with its caller: %v", err)
		}
		if _, bounded := r.Context().Deadline(); !bounded {
			t.Error("a detached write has no deadline")
		}
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodPost, "/", nil))
}

func TestRecover(t *testing.T) {
	refuse := func(w http.ResponseWriter, _ *http.Request, status int) { w.WriteHeader(status) }
	res := get(Recover(refuse)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })), nil)
	if res.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", res.Code)
	}

	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Error("http.ErrAbortHandler must reach net/http")
		}
	}()
	get(Recover(refuse)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })), nil)
}

func TestLimitRefusesPastTheBudget(t *testing.T) {
	h := LimitByIP(2)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for i, want := range []int{200, 200, 429} {
		res := get(h, nil)
		if res.Code != want {
			t.Fatalf("request %d = %d, want %d", i+1, res.Code, want)
		}
		if want == 429 && res.Header().Get("Retry-After") == "" {
			t.Error("a 429 must say when to come back")
		}
	}
}

func TestClientIP(t *testing.T) {
	for _, tc := range []struct{ name, peer, header, want string }{
		{"through the proxy", "10.0.1.7:4000", "203.0.113.9", "203.0.113.9"},
		{"from the web container", "172.18.0.4:4000", " 203.0.113.9 ", "203.0.113.9"},
		{"a mapped private peer", "[::ffff:10.0.1.7]:4000", "203.0.113.9", "203.0.113.9"},
		{"ipv6 visitors by /64", "10.0.1.7:4000", "2001:db8:1:2:3:4:5:6", "2001:db8:1:2::"},
		{"a public peer cannot name itself", "198.51.100.5:4000", "203.0.113.9", "198.51.100.5"},
		{"no header", "10.0.1.7:4000", "", "10.0.1.7"},
		{"a malformed header", "10.0.1.7:4000", "not-an-ip", "10.0.1.7"},
		{"a list is not an address", "10.0.1.7:4000", "203.0.113.9, 10.0.0.1", "10.0.1.7"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = tc.peer
		r.Header.Set("CF-Connecting-IP", tc.header)
		if got := clientIP(r); got != tc.want {
			t.Errorf("%s: clientIP = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Two visitors behind the same proxy used to spend one budget.
func TestVisitorsBehindOneProxyHaveTheirOwnBudgets(t *testing.T) {
	h := LimitByIP(1)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	ask := func(visitor string) int {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = "10.0.1.7:4000"
		r.Header.Set("CF-Connecting-IP", visitor)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, r)
		return res.Code
	}
	if got := []int{ask("203.0.113.1"), ask("203.0.113.2"), ask("203.0.113.1")}; !slices.Equal(got, []int{200, 200, 429}) {
		t.Errorf("statuses = %v, want 200 200 429", got)
	}
}
