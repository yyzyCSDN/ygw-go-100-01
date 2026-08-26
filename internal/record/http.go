package record

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func RegisterRoutes(mux *http.ServeMux, recorder *Recorder) {
	mux.HandleFunc("GET /api/v1/records", handleRecords(recorder))
	mux.HandleFunc("GET /api/v1/report", handleReport(recorder))
	mux.HandleFunc("POST /api/v1/records/rotate", handleRotate(recorder))
}

func handleRecords(recorder *Recorder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 50
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		records, err := recorder.Report(limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{
			"records": records,
			"count":   recorder.Count(),
			"handles": recorder.OpenHandles(),
		})
	}
}

func handleReport(recorder *Recorder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		records, err := recorder.Report(0)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		verified := 0
		for _, rec := range records {
			if recorder.Verify(rec) {
				verified++
			}
		}
		writeJSON(w, map[string]any{
			"total":    len(records),
			"verified": verified,
			"path":     recorder.Path(),
			"archives": recorder.Archives(),
		})
	}
}

func handleRotate(recorder *Recorder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := recorder.Rotate(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]bool{"rotated": true})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
