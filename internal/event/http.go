package event

import (
	"encoding/json"
	"net/http"
	"strconv"

	"runwaylights/internal/model"
)

type PublishRequest struct {
	Kind      string      `json:"kind"`
	CircuitID string      `json:"circuit"`
	Grade     model.Grade `json:"grade"`
	Seq       int64       `json:"seq"`
}

func RegisterRoutes(mux *http.ServeMux, bus *Bus) {
	mux.HandleFunc("GET /api/v1/events", handleHistory(bus))
	mux.HandleFunc("POST /api/v1/events/publish", handlePublish(bus))
}

func handleHistory(bus *Bus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		if raw := r.URL.Query().Get("limit"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		topic := r.URL.Query().Get("topic")
		events := bus.History(limit)
		if topic != "" {
			events = filterByTopic(events, topic)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"events": events,
			"last":   bus.LastSeq(),
		})
	}
}

func handlePublish(bus *Bus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req PublishRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		seq := bus.Publish(model.NewEvent(req.Kind, req.CircuitID, req.Grade, req.Seq, 0))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int64{"seq": seq})
	}
}

func filterByTopic(events []model.Event, topic string) []model.Event {
	out := make([]model.Event, 0, len(events))
	for _, e := range events {
		if e.Kind == topic {
			out = append(out, e)
		}
	}
	return out
}
