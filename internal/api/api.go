package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/middleware"
)

func HandleAPI(w http.ResponseWriter, r *http.Request) {
	var req JsonRPCRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	fmt.Println(err)
	if err != nil {
		entry := middleware.GetLogEntry(r)
		entry.Write(500, 0, http.Header{}, 0, err.Error())
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"data": "Hello, World!"}`))
}
