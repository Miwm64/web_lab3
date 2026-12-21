package csrf

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"

	"github.com/Miwm64/web_lab3/internal/logging"
)

const maxFormBodySize = 64 * 1024

type formTokenKey struct{}

func FormToken(ctx context.Context) string {
	token, _ := ctx.Value(formTokenKey{}).(string)
	return token
}

func (p *Protection) FormHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var token string
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			var err error
			token, err = p.ensureToken(w, r)
			if err != nil {
				logging.Failure(r.Context(), "generate CSRF token", err)
				http.Error(w, "Internal error", http.StatusInternalServerError)
				return
			}
		default:
			var ok bool
			token, ok = p.checkForm(w, r)
			if !ok {
				return
			}
		}

		ctx := context.WithValue(r.Context(), formTokenKey{}, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (p *Protection) checkForm(w http.ResponseWriter, r *http.Request) (string, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/x-www-form-urlencoded" {
		http.Error(w, "Expected URL-encoded form", http.StatusUnsupportedMediaType)
		return "", false
	}

	limited := http.MaxBytesReader(w, r.Body, maxFormBodySize)
	body, err := io.ReadAll(limited)
	_ = limited.Close()
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return "", false
	}
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return "", false
	}

	form, err := url.ParseQuery(string(body))
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return "", false
	}
	tokens := form["_csrf"]
	if len(tokens) != 1 || !p.validRequest(r, tokens[0]) {
		http.Error(w, "Invalid CSRF token", http.StatusForbidden)
		return "", false
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	return tokens[0], true
}
