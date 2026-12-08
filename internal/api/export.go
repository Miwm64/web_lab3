package api

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/Miwm64/web_lab3/internal/db"
	"github.com/Miwm64/web_lab3/internal/logging"
)

func (p *Handler) HandleCSVExport(w http.ResponseWriter, r *http.Request) {
	user, _, err := p.authenticate(r)
	if err != nil {
		logging.Failure(r.Context(), "authenticate history export", err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	writer := csv.NewWriter(w)
	started := false
	err = p.Hits.ExportHistory(r.Context(), user.ID, func(hits []db.Hit) error {
		if !started {
			started = true
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="history.csv"`)
			w.Header().Set("Cache-Control", "no-store")

			if err := writer.Write([]string{
				"id",
				"area_version_id",
				"x",
				"y",
				"r",
				"is_hit",
				"checked_at",
			}); err != nil {
				return err
			}
		}
		for _, hit := range hits {
			err := writer.Write([]string{
				strconv.FormatInt(hit.ID, 10),
				strconv.FormatInt(hit.AreaVersionID, 10),
				strconv.FormatFloat(hit.X, 'f', -1, 64),
				strconv.FormatFloat(hit.Y, 'f', -1, 64),
				strconv.FormatFloat(hit.R, 'f', -1, 64),
				strconv.FormatBool(hit.IsHit),
				hit.CheckedAt.Time.UTC().Format(time.RFC3339Nano),
			})
			if err != nil {
				return err
			}
		}

		writer.Flush()
		if err := writer.Error(); err != nil {
			return err
		}
		return http.NewResponseController(w).Flush()
	})
	if err != nil {
		logging.Failure(r.Context(), "export history", err)
		if started {
			panic(http.ErrAbortHandler)
		}
		http.Error(w, "Internal error", http.StatusInternalServerError)
	}
}
