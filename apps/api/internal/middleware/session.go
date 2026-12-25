package middleware

import (
	"context"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"kun-galgame-sticker-api/internal/platform/identity/dto"
	"kun-galgame-sticker-api/internal/platform/identity/oauth"
	"kun-galgame-sticker-api/internal/platform/identity/service"
	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/response"
)

const (
	cookieAccess  = "kun_oauth_access"
	cookieRefresh = "kun_oauth_refresh"
	cookieUser    = "kun_oauth_user"

	refreshTTLSec      = 60 * 60 * 24 * 7
	accessSafetyWindow = 30
)

type userKey struct{}

// CurrentUser is the signed-in user, or nil. Only a route behind Optional or
// Require has one.
func CurrentUser(ctx context.Context) *dto.User {
	user, _ := ctx.Value(userKey{}).(*dto.User)
	return user
}

// Session resolves who a request is from. The browser holds the OP's tokens in
// httpOnly cookies, plus a copy of the user so that not every request costs a
// userinfo round trip.
//
// Nothing in a cookie is evidence by itself: the access token's signature is
// the OP's to check, and this service never sees its key. What makes the user
// copy trustworthy is that it is sealed -- authenticated with a key only this
// service has, over both the user and the access token it was fetched with --
// so it only ever says what the OP said about that exact token.
type Session struct {
	auth    *service.AuthService
	sealKey []byte
	secure  bool
}

// NewSession derives the sealing key from the OAuth client secret. Without a
// secret there is nothing to seal with, and every request asks the OP.
func NewSession(auth *service.AuthService, clientSecret string, secure bool) (*Session, error) {
	s := &Session{auth: auth, secure: secure}
	if clientSecret == "" {
		return s, nil
	}
	key, err := hkdf.Key(sha256.New, []byte(clientSecret), nil, "kun-galgame-sticker session user v1", sha256.Size)
	if err != nil {
		return nil, err
	}
	s.sealKey = key
	return s, nil
}

// Optional attaches the user when there is one and lets everyone through.
func (s *Session) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, withUser(r, s.resolve(w, r)))
	})
}

// Require refuses an anonymous request.
func (s *Session) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := s.resolve(w, r)
		if user == nil {
			response.Error(w, errors.ErrUnauthorized("not signed in"))
			return
		}
		next.ServeHTTP(w, withUser(r, user))
	})
}

func withUser(r *http.Request, user *dto.User) *http.Request {
	if user == nil {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), userKey{}, user))
}

func (s *Session) resolve(w http.ResponseWriter, r *http.Request) *dto.User {
	access, sealed := cookie(r, cookieAccess), cookie(r, cookieUser)

	// The expiry is read unverified, and only to choose between asking the OP
	// about this token and refreshing it.
	if left := secondsLeft(access); left > accessSafetyWindow {
		if user := s.unseal(sealed, access); user != nil {
			return user
		}
		user, appErr := s.auth.FetchUser(r.Context(), access)
		if appErr != nil {
			return nil
		}
		s.setUser(w, user, access, left)
		return user
	}

	refresh := cookie(r, cookieRefresh)
	if refresh == "" {
		if sealed != "" {
			s.Clear(w)
		}
		return nil
	}
	tokens, user, appErr := s.auth.Refresh(r.Context(), refresh)
	if appErr != nil {
		s.Clear(w)
		return nil
	}
	s.Persist(w, tokens, user)
	return user
}

// Persist writes a signed-in session.
func (s *Session) Persist(w http.ResponseWriter, tokens *oauth.Tokens, user *dto.User) {
	s.setCookie(w, cookieAccess, tokens.AccessToken, tokens.ExpiresIn)
	s.setCookie(w, cookieRefresh, tokens.RefreshToken, refreshTTLSec)
	s.setUser(w, user, tokens.AccessToken, tokens.ExpiresIn)
}

// Clear signs the browser out.
func (s *Session) Clear(w http.ResponseWriter) {
	for _, name := range []string{cookieAccess, cookieRefresh, cookieUser} {
		s.setCookie(w, name, "", -1)
	}
}

// RefreshToken is what a logout revokes.
func (s *Session) RefreshToken(r *http.Request) string { return cookie(r, cookieRefresh) }

func (s *Session) setUser(w http.ResponseWriter, user *dto.User, access string, maxAge int) {
	if sealed := s.seal(user, access); sealed != "" {
		s.setCookie(w, cookieUser, sealed, maxAge)
	}
}

func (s *Session) setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// seal is base64url(user) "." base64url(mac).
func (s *Session) seal(user *dto.User, access string) string {
	if s.sealKey == nil {
		return ""
	}
	raw, err := json.Marshal(user)
	if err != nil {
		return ""
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	return payload + "." + base64.RawURLEncoding.EncodeToString(s.mac(payload, access))
}

func (s *Session) unseal(sealed, access string) *dto.User {
	payload, tag, found := strings.Cut(sealed, ".")
	if !found || s.sealKey == nil {
		return nil
	}
	mac, err := base64.RawURLEncoding.DecodeString(tag)
	if err != nil || !hmac.Equal(mac, s.mac(payload, access)) {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil
	}
	var user dto.User
	if json.Unmarshal(raw, &user) != nil {
		return nil
	}
	return &user
}

// mac separates its two inputs with a byte neither can contain: the payload is
// base64url, and a cookie value has no NUL.
func (s *Session) mac(payload, access string) []byte {
	h := hmac.New(sha256.New, s.sealKey)
	h.Write([]byte(payload))
	h.Write([]byte{0})
	h.Write([]byte(access))
	return h.Sum(nil)
}

func cookie(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// secondsLeft is how long a JWT claims to have left, and 0 for anything that
// is not one.
func secondsLeft(token string) int {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return 0
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(raw, &claims) != nil {
		return 0
	}
	return int(claims.Exp - time.Now().Unix())
}
