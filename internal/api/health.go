package api

import (
	"encoding/json"
	"net/http"
)

/*
handler for /health endpoint. (Setting standard for writing new endpoint handlers)

desc: simple healthcheck endpoint
*/
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
