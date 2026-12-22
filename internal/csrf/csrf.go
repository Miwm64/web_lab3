package csrf

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Miwm64/web_lab3/internal/logging"
)

const (
	cookieName        = "__Host-csrf"
	sessionCookieName = "session"
	headerName        = "X-CSRF-Token"
	nonceSize         = 32
)

type Protection struct {
	secret []byte
}

func New(secret []byte) (*Protection, error) {
	if len(secret) < 32 {
		return nil, errors.New("CSRF secret must be at least 32 bytes")
	}

	return &Protection{
		secret: append([]byte(nil), secret...),
	}, nil
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}

	return cookie.Value
}

func (p *Protection) sign(session, nonce string) string {
	mac := hmac.New(sha256.New, p.secret)
	sessionHash := sha256.Sum256([]byte(session))

	mac.Write(sessionHash[:])
	mac.Write([]byte(nonce))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (p *Protection) generate(session string) (string, error) {
	var random [nonceSize]byte

	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}

	nonce := base64.RawURLEncoding.EncodeToString(random[:])

	return nonce + "." + p.sign(session, nonce), nil
}

func (p *Protection) valid(session, token string) bool {
	nonce, signature, ok := strings.Cut(token, ".")
	if !ok {
		return false
	}

	if len(nonce) != base64.RawURLEncoding.EncodedLen(nonceSize) ||
		len(signature) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return false
	}

	expected := p.sign(session, nonce)

	return hmac.Equal([]byte(signature), []byte(expected))
}

func (p *Protection) HandleToken(w http.ResponseWriter, r *http.Request) {
	token, err := p.ensureToken(w, r)
	if err != nil {
		logging.Failure(r.Context(), "generate CSRF token", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	_ = json.NewEncoder(w).Encode(struct {
		Token string `json:"token"`
	}{
		Token: token,
	})
}

func (p *Protection) ensureToken(w http.ResponseWriter, r *http.Request) (string, error) {
	session := sessionToken(r)
	if cookie, err := r.Cookie(cookieName); err == nil && p.valid(session, cookie.Value) {
		return cookie.Value, nil
	}

	token, err := p.generate(session)
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	return token, nil
}

func (p *Protection) validRequest(r *http.Request, token string) bool {
	cookie, err := r.Cookie(cookieName)
	return err == nil && token != "" &&
		hmac.Equal([]byte(cookie.Value), []byte(token)) && p.valid(sessionToken(r), token)
}

func (p *Protection) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		if !p.validRequest(r, r.Header.Get(headerName)) {
			http.Error(w, "Invalid CSRF token", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
