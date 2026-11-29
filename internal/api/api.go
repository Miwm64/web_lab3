package api

import (
	"net/http"
)

func HandleAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"data": "Hello, World!"}`))
}
