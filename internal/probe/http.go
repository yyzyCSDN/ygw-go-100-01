package probe

import (
	"encoding/json"
	"net/http"
)

type FailureRequest struct {
	ID   string `json:"id"`
	Fail bool   `json:"fail"`
}

type BlockRequest struct {
	ID string `json:"id"`
}

func RegisterRoutes(mux *http.ServeMux, sim *Sim) {
	mux.HandleFunc("GET /api/v1/probe", handleDiag(sim))
	mux.HandleFunc("POST /api/v1/probe/fail", handleFail(sim))
	mux.HandleFunc("POST /api/v1/probe/block", handleBlock(sim))
}

func handleDiag(sim *Sim) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sim.Diag())
	}
}

func handleFail(sim *Sim) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req FailureRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sim.SetFailure(req.ID, req.Fail)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": req.ID, "fail": req.Fail})
	}
}

func handleBlock(sim *Sim) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BlockRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sim.BlockConfirm(req.ID)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": req.ID, "confirm": "blocked"})
	}
}
