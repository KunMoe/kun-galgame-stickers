// Package middleware holds the net/http middleware the routes are built from.
package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"
)

type Middleware func(http.Handler) http.Handler

// Chain composes middleware in reading order: the first one sees the request
// first.
func Chain(mws ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		for _, mw := range slices.Backward(mws) {
			next = mw(next)
		}
		return next
	}
}

// Recover turns a panic into a response in the caller's error dialect.
// http.ErrAbortHandler is net/http's own signal to drop the connection and is
// left alone.
func Recover(refuse func(http.ResponseWriter, *http.Request, int)) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				cause := recover()
				if cause == nil {
					return
				}
				if cause == http.ErrAbortHandler {
					panic(cause)
				}
				slog.Error("panic", "cause", cause, "method", r.Method, "path", r.URL.Path,
					"stack", string(debug.Stack()))
				refuse(w, r, http.StatusInternalServerError)
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Header sets response headers before the handler runs, so a refusal further
// in can still override them.
func Header(name, value string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(name, value)
			next.ServeHTTP(w, r)
		})
	}
}

// Detach lets a write finish after its caller has gone. Several of them are
// more than one step -- a row, then its pack's search column -- and a closed
// tab should not leave the second one undone. The timeout bounds what the
// client's disconnect no longer does.
func Detach(timeout time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), timeout)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ETag tags a successful response with a hash of its body. It buffers the
// response, so it belongs on small JSON documents and never on a download.
// http.ServeContent does the If-None-Match comparison.
func ETag(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buffered := &bufferedResponse{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(buffered, r)

		body := buffered.body.Bytes()
		if buffered.status != http.StatusOK {
			w.WriteHeader(buffered.status)
			_, _ = w.Write(body)
			return
		}
		sum := sha256.Sum256(body)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
	})
}

type bufferedResponse struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (b *bufferedResponse) WriteHeader(status int)      { b.status = status }
func (b *bufferedResponse) Write(p []byte) (int, error) { return b.body.Write(p) }
