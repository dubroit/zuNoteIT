package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Presence is one connected device, as shown in the header.
type Presence struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type client struct {
	id, label string
	ch        chan []byte
}

// Hub fans events out to every open Server-Sent Events connection.
type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

func NewHub() *Hub { return &Hub{clients: map[*client]struct{}{}} }

func frame(event string, v any) []byte {
	b, _ := json.Marshal(v)
	return []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, b))
}

func (h *Hub) presenceLocked() []Presence {
	seen := map[string]int{}
	out := []Presence{}
	for c := range h.clients {
		if i, ok := seen[c.id]; ok {
			out[i] = Presence{c.id, c.label}
			continue
		}
		seen[c.id] = len(out)
		out = append(out, Presence{c.id, c.label})
	}
	return out
}

func (h *Hub) Presence() []Presence {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.presenceLocked()
}

func (h *Hub) broadcastLocked(msg []byte) {
	for c := range h.clients {
		select {
		case c.ch <- msg:
		default: // too slow: drop it, the browser reconnects and resyncs
			delete(h.clients, c)
			close(c.ch)
		}
	}
}

func (h *Hub) Broadcast(event string, v any) {
	msg := frame(event, v)
	h.mu.Lock()
	h.broadcastLocked(msg)
	h.mu.Unlock()
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	msg := frame("clients", h.presenceLocked())
	h.broadcastLocked(msg)
	h.mu.Unlock()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.ch)
	}
	msg := frame("clients", h.presenceLocked())
	h.broadcastLocked(msg)
	h.mu.Unlock()
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	id := cleanLabel(r.URL.Query().Get("id"), 64)
	if id == "" {
		id = fmt.Sprintf("anon-%d", time.Now().UnixNano())
	}
	c := &client{id: id, label: cleanLabel(r.URL.Query().Get("label"), 40), ch: make(chan []byte, 64)}

	hd := w.Header()
	hd.Set("Content-Type", "text/event-stream")
	hd.Set("Cache-Control", "no-cache, no-transform")
	hd.Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	write := func(b []byte) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := w.Write(b); err != nil {
			return false
		}
		fl.Flush()
		return true
	}
	if !write([]byte("retry: 1500\n\n")) {
		return
	}
	s.hub.add(c)
	defer s.hub.remove(c)

	tick := time.NewTicker(20 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-c.ch:
			if !ok || !write(msg) {
				return
			}
		case <-tick.C:
			if !write([]byte(": ping\n\n")) {
				return
			}
		}
	}
}
