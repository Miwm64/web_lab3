package proxy

import (
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"time"

	"github.com/Miwm64/web_lab3/internal/auth"
	"github.com/Miwm64/web_lab3/internal/csrf"
	"github.com/Miwm64/web_lab3/internal/logging"
)

func NewLab4(rawURL, token string) (http.Handler, error) {
	target, err := url.Parse(rawURL)
	if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") ||
		target.User != nil || (target.Path != "" && target.Path != "/") || target.ForceQuery ||
		target.RawQuery != "" || target.Fragment != "" {
		return nil, errors.New("LAB4_URL must be an HTTP origin")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.ResponseHeaderTimeout = 5 * time.Second

	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(req *httputil.ProxyRequest) {
			req.SetURL(target)
			ctx := req.In.Context()
			req.Out.Header.Del("Cookie")
			req.Out.Header.Set("Authorization", "Bearer "+token)
			req.Out.Header.Set("X-User-Id", strconv.FormatInt(auth.UserID(ctx), 10))
			req.Out.Header.Set("X-CSRF-Token", csrf.FormToken(ctx))
		},
		ModifyResponse: func(response *http.Response) error {
			response.Header.Del("Set-Cookie")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logging.Failure(r.Context(), "proxy lab4", err)
			http.Error(w, "Lab 4 unavailable", http.StatusServiceUnavailable)
		},
	}, nil
}
