package circuit

import (
	"encoding/json"
	"net/http"

	"runwaylights/internal/model"
)

type ReportRequest struct {
	ID    string      `json:"id"`
	Fault bool        `json:"fault"`
	Grade model.Grade `json:"grade"`
}

type Reporter interface {
	HandleStatusReport(id string, report model.Report) error
}

type Recovery interface {
	ApplyRecovery() error
}

func RegisterRoutes(mux *http.ServeMux, reg *Registry, reporter Reporter, recovery Recovery) {
	mux.HandleFunc("GET /api/v1/circuits", handleList(reg))
	mux.HandleFunc("POST /api/v1/circuits/report", handleReport(reporter))
	mux.HandleFunc("POST /api/v1/circuits/recover", handleRecover(recovery))
}

func handleList(reg *Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap := reg.Snapshot()
		writeJSON(w, map[string]any{
			"circuits":   snap.Items,
			"total":      snap.Total,
			"online":     snap.Online,
			"faults":     snap.Faults,
			"backups":    snap.Backups,
			"online_ids": reg.OnlineIDs(),
		})
	}
}

func handleReport(reporter Reporter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ReportRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.ID == "" {
			http.Error(w, "id required", http.StatusBadRequest)
			return
		}
		if err := reporter.HandleStatusReport(req.ID, model.NewReport(req.ID, req.Fault, req.Grade, 0)); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"id": req.ID, "result": "recorded"})
	}
}

func handleRecover(recovery Recovery) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := recovery.ApplyRecovery(); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]bool{"recovered": true})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
