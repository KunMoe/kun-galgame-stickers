package middleware

import (
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"kun-galgame-sticker-api/pkg/errors"
	"kun-galgame-sticker-api/pkg/response"

	"github.com/go-chi/httprate"
)

// LimitByIP counts per visitor address.
func LimitByIP(perMinute int) Middleware {
	return limitBy(perMinute, func(r *http.Request) (string, error) { return clientIP(r), nil })
}

// LimitByUser counts per signed-in user, falling back to the visitor address
// for anonymous callers -- a whole office behind one NAT would otherwise share
// a single write budget. It has to run after the session middleware.
func LimitByUser(perMinute int) Middleware {
	return limitBy(perMinute, func(r *http.Request) (string, error) {
		if user := CurrentUser(r.Context()); user != nil {
			return "u" + strconv.Itoa(user.ID), nil
		}
		return clientIP(r), nil
	})
}

func limitBy(perMinute int, key httprate.KeyFunc) Middleware {
	return httprate.LimitBy(perMinute, time.Minute, key,
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			response.Error(w, errors.New(errors.CodeBiz, "too many requests", http.StatusTooManyRequests))
		}))
}

// clientIP is the visitor's address, by the rule infra and its other sites
// share. Every request arrives through Traefik or from the web container, so
// the peer alone would put the whole site on one budget; Cloudflare names the
// visitor in CF-Connecting-IP, and the web container passes that on when it
// renders a page.
//
// The header is believed only from a private peer, so a caller that reaches
// this port directly cannot name its own address. One that reaches Traefik
// around Cloudflare still can: closing that is the origin firewall's job.
//
// An IPv6 address is cut to its /64, the smallest block one visitor gets.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap()
	if addr.IsPrivate() || addr.IsLoopback() {
		forwarded, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP")))
		if err == nil {
			addr = forwarded
		}
	}
	return httprate.CanonicalizeIP(addr.WithZone("").String())
}
