// Package request reads what a client sent.
package request

import (
	"encoding/json"
	stderrors "errors"
	"io"
	"net/http"

	"kun-galgame-sticker-api/pkg/errors"
)

// JSON decodes a body. An empty one is the zero value, not an error: several
// writes take only optional fields.
func JSON[T any](r *http.Request) (T, *errors.AppError) {
	var out T
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if TooLarge(err) {
			return out, errors.New(errors.CodeBiz, "request body too large", http.StatusRequestEntityTooLarge)
		}
		return out, errors.ErrInvalidParams("could not read the request body")
	}
	if len(body) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, errors.ErrInvalidParams("malformed json body")
	}
	return out, nil
}

// TooLarge reports that a read ran into the server's body limit.
func TooLarge(err error) bool {
	_, ok := stderrors.AsType[*http.MaxBytesError](err)
	return ok
}
