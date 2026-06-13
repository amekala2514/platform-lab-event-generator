package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/amekala2514/platform-lab-event-generator/internal/producer"
	"github.com/google/uuid"
)

type Event struct {
	EventID   string         `json:"event_id"`
	EventType string         `json:"event_type"`
	Timestamp string         `json:"timestamp"`
	Source    string         `json:"source"`
	Payload   map[string]any `json:"payload"`
}

func Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func Events(p *producer.Producer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var e Event
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, fmt.Sprintf("bad json: %v", err), http.StatusBadRequest)
			return
		}
		if e.EventID == "" {
			e.EventID = uuid.NewString()
		}
		if e.Timestamp == "" {
			e.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
		}
		if e.Source == "" {
			e.Source = "manual"
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := p.Publish(ctx, e.EventID, e); err != nil {
			http.Error(w, fmt.Sprintf("publish: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"event_id": e.EventID})
	}
}

func Generate(p *producer.Producer) http.HandlerFunc {
	types := []string{"page_view", "click", "search", "purchase", "signup"}
	return func(w http.ResponseWriter, r *http.Request) {
		n := 10
		if q := r.URL.Query().Get("n"); q != "" {
			if v, err := strconv.Atoi(q); err == nil && v > 0 && v <= 10000 {
				n = v
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		sent := 0
		for i := 0; i < n; i++ {
			e := Event{
				EventID:   uuid.NewString(),
				EventType: types[rand.Intn(len(types))],
				Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
				Source:    "synthetic",
				Payload: map[string]any{
					"user_id": fmt.Sprintf("user-%d", rand.Intn(1000)),
					"value":   rand.Float64() * 100,
					"seq":     i,
				},
			}
			if err := p.Publish(ctx, e.EventID, e); err != nil {
				http.Error(w, fmt.Sprintf("publish failed at %d: %v", i, err), http.StatusInternalServerError)
				return
			}
			sent++
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"sent": sent})
	}
}
