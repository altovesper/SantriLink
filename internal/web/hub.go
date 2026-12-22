package web

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"
)

// Hub fans server-sent events out to every open dashboard of a pesantren.
type Hub struct {
	mu   sync.Mutex
	subs map[uuid.UUID]map[chan string]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[uuid.UUID]map[chan string]struct{}{}} }

func (h *Hub) subscribe(p uuid.UUID) chan string {
	ch := make(chan string, 8)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[p] == nil {
		h.subs[p] = map[chan string]struct{}{}
	}
	h.subs[p][ch] = struct{}{}
	return ch
}

func (h *Hub) unsubscribe(p uuid.UUID, ch chan string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subs[p], ch)
}

// Publish sends one rendered event. A slow listener misses it rather than
// blocking the request that caused it; its next event brings it up to date.
func (h *Hub) Publish(p uuid.UUID, event string, c templ.Component) {
	var buf bytes.Buffer
	if err := c.Render(context.Background(), &buf); err != nil {
		return
	}
	data := strings.ReplaceAll(buf.String(), "\n", "")
	msg := fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[p] {
		select {
		case ch <- msg:
		default:
		}
	}
}

// Listeners is how many dashboards are open, for tests and the log.
func (h *Hub) Listeners(p uuid.UUID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs[p])
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	ch := s.Hub.subscribe(s.pesantren.ID)
	defer s.Hub.unsubscribe(s.pesantren.ID, ch)
	fmt.Fprint(w, ": connected\n\n")
	if err := rc.Flush(); err != nil {
		return
	}
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			if _, err := fmt.Fprint(w, msg); err != nil {
				return
			}
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}
