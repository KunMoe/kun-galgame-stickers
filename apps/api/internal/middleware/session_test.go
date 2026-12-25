package middleware

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"kun-galgame-sticker-api/internal/platform/identity/oauth"
	"kun-galgame-sticker-api/internal/platform/identity/service"
	"kun-galgame-sticker-api/pkg/config"
	"kun-galgame-sticker-api/pkg/userclient"
)

func token(sub string, ttl time.Duration, signature string) string {
	claims := fmt.Sprintf(`{"sub":%q,"exp":%d}`, sub, time.Now().Add(ttl).Unix())
	return "e30." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + "." + signature
}

// op is an OP that knows one signature and counts how often it is asked.
func op(t *testing.T) (*service.AuthService, *atomic.Int32) {
	t.Helper()
	var asked atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /oauth/userinfo", func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+genuine {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":"invalid_token"}`)
			return
		}
		fmt.Fprint(w, `{"sub":"reader","id":7,"name":"鲲 \"quoted\"; ,","roles":[],"site_roles":[]}`)
	})
	mux.HandleFunc("POST /oauth/token", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"access_token":%q,"refresh_token":"rotated","expires_in":3600}`, genuine)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return service.New(oauth.NewClient(config.OAuthConfig{ServerURL: server.URL}), userclient.New(userclient.Config{})), &asked
}

var genuine = token("reader", time.Hour, "genuine")

func ask(t *testing.T, session *Session, cookies ...*http.Cookie) (status, uid int, set map[string]*http.Cookie) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res := httptest.NewRecorder()
	session.Require(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		uid = CurrentUser(r.Context()).ID
	})).ServeHTTP(res, req)
	set = map[string]*http.Cookie{}
	for _, c := range res.Result().Cookies() {
		set[c.Name] = c
	}
	return res.Code, uid, set
}

func TestSessionSealsWhatTheOPSaid(t *testing.T) {
	auth, asked := op(t)
	session, err := NewSession(auth, "client secret", true)
	if err != nil {
		t.Fatal(err)
	}
	access := &http.Cookie{Name: cookieAccess, Value: genuine}

	status, uid, set := ask(t, session, access)
	if status != http.StatusOK || uid != 7 || asked.Load() != 1 {
		t.Fatalf("first request: status %d uid %d asked %d", status, uid, asked.Load())
	}
	user := set[cookieUser]
	if user == nil || !user.HttpOnly || !user.Secure || user.SameSite != http.SameSiteLaxMode {
		t.Fatalf("user cookie = %+v, want one that is httpOnly, secure and lax", user)
	}

	if status, uid, _ = ask(t, session, access, user); status != http.StatusOK || uid != 7 || asked.Load() != 1 {
		t.Fatalf("sealed request: status %d uid %d asked %d, want it answered without the OP", status, uid, asked.Load())
	}
}

// The access token's signature is never checked here, so a forged pair of
// cookies that merely agree with each other must get nowhere.
func TestSessionRefusesForgedCookies(t *testing.T) {
	auth, _ := op(t)
	session, err := NewSession(auth, "client secret", true)
	if err != nil {
		t.Fatal(err)
	}
	_, _, set := ask(t, session, &http.Cookie{Name: cookieAccess, Value: genuine})
	sealed := set[cookieUser].Value

	forgedToken := token("admin", time.Hour, "forged")
	forgedUser, _ := json.Marshal(map[string]any{"sub": "admin", "id": 1, "roles": []string{"admin"}})
	payload := base64.RawURLEncoding.EncodeToString(forgedUser)

	for name, value := range map[string]string{
		"plain json":                 string(forgedUser),
		"unsealed":                   payload,
		"empty seal":                 payload + ".",
		"another payload's seal":     payload + sealed[len(sealed)-44:],
		"a real seal, another token": sealed,
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Cookie", cookieAccess+"="+forgedToken+"; "+cookieUser+"="+value)
			res := httptest.NewRecorder()
			session.Require(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				t.Errorf("let in as %+v", CurrentUser(r.Context()))
			})).ServeHTTP(res, req)
			if res.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", res.Code)
			}
		})
	}
}

func TestSessionWithoutASecretAlwaysAsksTheOP(t *testing.T) {
	auth, asked := op(t)
	session, err := NewSession(auth, "", false)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, uid, set := ask(t, session, &http.Cookie{Name: cookieAccess, Value: genuine}); uid != 7 || len(set) != 0 {
			t.Fatalf("uid %d cookies %v, want uid 7 and nothing stored", uid, set)
		}
	}
	if asked.Load() != 2 {
		t.Errorf("asked the OP %d times, want 2", asked.Load())
	}
}

func TestSessionRefreshesAnExpiredToken(t *testing.T) {
	auth, _ := op(t)
	session, err := NewSession(auth, "client secret", false)
	if err != nil {
		t.Fatal(err)
	}
	status, uid, set := ask(t, session,
		&http.Cookie{Name: cookieAccess, Value: token("reader", -time.Hour, "genuine")},
		&http.Cookie{Name: cookieRefresh, Value: "live"})
	if status != http.StatusOK || uid != 7 {
		t.Fatalf("status %d uid %d", status, uid)
	}
	if set[cookieAccess].Value != genuine || set[cookieRefresh].Value != "rotated" || set[cookieUser] == nil {
		t.Errorf("cookies = %v, want the rotated session", set)
	}
}
