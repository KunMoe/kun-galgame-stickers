// Package response writes the house envelope, {code, message, data}.
package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"kun-galgame-sticker-api/pkg/errors"
)

const contentTypeJSON = "application/json; charset=utf-8"

type envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// Handle adapts an endpoint that returns its result instead of writing it.
// Nothing reaches the wire until the endpoint has finished, so a refusal can
// never be followed by a success body.
func Handle(endpoint func(*http.Request) (any, *errors.AppError)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, appErr := endpoint(r)
		if appErr != nil {
			Error(w, appErr)
			return
		}
		OK(w, data)
	}
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, contentTypeJSON, envelope{Code: errors.CodeOK, Message: "ok", Data: data})
}

// Error always emits data, as OK does. The two used to disagree -- success
// carried a data key and failure did not -- so a client could not decode both
// with one type.
//
// A failure is about this moment, so it drops whatever cache policy the route
// set for its answers: the avatar pool's would keep a 500 on the CDN for a day.
func Error(w http.ResponseWriter, err *errors.AppError) {
	w.Header().Set("Cache-Control", "no-store")
	JSON(w, err.StatusCode, contentTypeJSON, envelope{Code: err.Code, Message: err.Message})
}

// Bare writes v without an envelope, for the public face.
func Bare(w http.ResponseWriter, v any) { JSON(w, http.StatusOK, contentTypeJSON, v) }

// JSON marshals before it writes: an encoding failure half way through a
// streamed body would already have promised a 200.
func JSON(w http.ResponseWriter, status int, contentType string, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode response", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
