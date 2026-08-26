package console

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"runwaylights/internal/model"
)

type CommandRequest struct {
	Command string `json:"command"`
	Arg     string `json:"arg"`
}

func RegisterRoutes(mux *http.ServeMux, console *Console) {
	mux.HandleFunc("GET /", handleIndex(console))
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /api/v1/status", handleStatus(console))
	mux.HandleFunc("GET /api/v1/diag", handleDiag(console))
	mux.HandleFunc("GET /api/v1/console/report", handleConsoleReport(console))
	mux.HandleFunc("GET /api/v1/grades", handleGrades)
	mux.HandleFunc("POST /api/v1/console", handleCommand(console))
}

func handleIndex(console *Console) http.HandlerFunc {
	content, err := os.ReadFile(filepath.Join("web", "console.html"))
	return func(w http.ResponseWriter, r *http.Request) {
		if err != nil {
			http.Error(w, "frontend missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}

func handleStatus(console *Console) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"status": console.Summary(),
			"grades": model.GradeNames(),
			"events": console.bus.History(10),
		})
	}
}

func handleDiag(console *Console) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, console.Diag())
	}
}

func handleConsoleReport(console *Console) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, console.Report(100))
	}
}

func handleGrades(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"grades": model.GradeNames()})
}

func handleCommand(console *Console) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CommandRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := console.Command(req.Command, req.Arg)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]string{"result": result})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
