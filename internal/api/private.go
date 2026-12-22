package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/Miwm64/web_lab3/internal/logging"
	"github.com/Miwm64/web_lab3/internal/service"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func PrivateAreaRouter(areas *service.Areas, token string) http.Handler {
	tokenHash := sha256.Sum256([]byte(token))
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, credential, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			hash := sha256.Sum256([]byte(credential))
			if token == "" || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(hash[:], tokenHash[:]) != 1 {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/internal/v1/area-versions", func(w http.ResponseWriter, r *http.Request) {
		versions, err := areas.List(r.Context())
		writeAreaResponse(w, r, struct {
			Versions []service.Area `json:"versions"`
		}{Versions: versions}, err)
	})

	r.Post("/internal/v1/area-evaluations", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBodySize))
		var sizeErr *http.MaxBytesError
		if errors.As(err, &sizeErr) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}

		var req service.AreaEvaluationRequest
		if err != nil || json.Unmarshal(body, &req) != nil {
			http.Error(w, "Invalid JSON request", http.StatusBadRequest)
			return
		}

		evaluations, err := areas.Evaluate(r.Context(), req)
		writeAreaResponse(w, r, struct {
			Evaluations []service.AreaEvaluation `json:"evaluations"`
		}{Evaluations: evaluations}, err)
	})

	return r
}

func writeAreaResponse(w http.ResponseWriter, r *http.Request, result any, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidParams):
		http.Error(w, "Invalid parameters", http.StatusBadRequest)
	case errors.Is(err, service.ErrAreaVersionMissing):
		http.Error(w, "Area version not found", http.StatusNotFound)
	case err != nil:
		logging.Failure(r.Context(), r.URL.Path, err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
	default:
		body, err := json.Marshal(result)
		if err != nil {
			logging.Failure(r.Context(), r.URL.Path, err)
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(body); err != nil {
			logging.Failure(r.Context(), r.URL.Path, err)
		}
	}
}
