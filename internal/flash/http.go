package flash

import (
	"encoding/json"
	"net/http"

	"runwaylights/internal/model"
)

type StartRequest struct {
	Circuits []string    `json:"circuits"`
	Grade    model.Grade `json:"grade"`
}

type Starter interface {
	StartFlash(ids []string) error
	FlashPhase() model.FlashPhase
	FlashPattern() []string
	FlashNext() (string, bool)
}

func RegisterRoutes(mux *http.ServeMux, starter Starter) {
	mux.HandleFunc("POST /api/v1/flash/start", handleStart(starter))
	mux.HandleFunc("GET /api/v1/flash/status", handleStatus(starter))
	mux.HandleFunc("POST /api/v1/flash/next", handleNext(starter))
}

func handleStart(starter Starter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req StartRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(req.Circuits) == 0 {
			http.Error(w, "circuits required", http.StatusBadRequest)
			return
		}
		if err := starter.StartFlash(req.Circuits); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]string{"status": "armed"})
	}
}

func handleStatus(starter Starter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"phase":   starter.FlashPhase(),
			"pattern": starter.FlashPattern(),
		})
	}
}

func handleNext(starter Starter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := starter.FlashNext()
		if !ok {
			http.Error(w, "flash not active", http.StatusConflict)
			return
		}
		writeJSON(w, map[string]string{"circuit": id})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
