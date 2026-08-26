package alarm

import (
	"encoding/json"
	"net/http"
)

type AckRequest struct {
	ID string `json:"id"`
}

func RegisterRoutes(mux *http.ServeMux, manager *Manager) {
	mux.HandleFunc("GET /api/v1/alarms", handleList(manager))
	mux.HandleFunc("POST /api/v1/alarms/ack", handleAck(manager))
}

func handleList(manager *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"alarms":   manager.List(),
			"unacked":  manager.Unacked(),
			"switches": manager.Switches(),
		})
	}
}

func handleAck(manager *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req AckRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !manager.Ack(req.ID) {
			http.Error(w, "alarm not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]bool{"acked": true})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
