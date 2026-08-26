package level

import (
	"encoding/json"
	"net/http"

	"runwaylights/internal/model"
)

type GradeRequest struct {
	Circuit string      `json:"circuit"`
	Grade   model.Grade `json:"grade"`
}

type LocalRequest struct {
	Circuit string `json:"circuit"`
	Local   bool   `json:"local"`
}

type EventRequest struct {
	Circuit string      `json:"circuit"`
	Grade   model.Grade `json:"grade"`
	Seq     int64       `json:"seq"`
	Kind    string      `json:"kind"`
}

func RegisterRoutes(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("POST /api/v1/level", handleGrade(svc))
	mux.HandleFunc("POST /api/v1/level/local", handleLocal(svc))
	mux.HandleFunc("POST /api/v1/events", handleEvent(svc))
}

func handleGrade(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req GradeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !req.Grade.Valid() {
			http.Error(w, "invalid grade", http.StatusBadRequest)
			return
		}
		if req.Circuit != "" {
			if err := svc.SetGrade(req.Circuit, req.Grade); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			writeJSON(w, map[string]string{"circuit": req.Circuit, "grade": req.Grade.String()})
			return
		}
		applied, err := svc.SetGradeAll(req.Grade)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]int{"applied": applied})
	}
}

func handleLocal(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LocalRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := svc.SetLocal(req.Circuit, req.Local); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"circuit": req.Circuit, "local": req.Local})
	}
}

func handleEvent(svc *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req EventRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := svc.HandleEvent(model.NewEvent(req.Kind, req.Circuit, req.Grade, req.Seq, 0)); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, map[string]bool{"applied": true})
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
