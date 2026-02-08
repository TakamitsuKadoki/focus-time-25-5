package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"focus-timer/templates"
	"focus-timer/timer"

	"github.com/a-h/templ"
)

type Handler struct {
	timer       *timer.Timer
	subscribers map[chan string]struct{}
	subMu       sync.RWMutex
	notify      chan struct{}
}

func New(t *timer.Timer) *Handler {
	h := &Handler{
		timer:       t,
		subscribers: make(map[chan string]struct{}),
		notify:      make(chan struct{}, 1),
	}

	t.SetOnPhaseComplete(func(phase timer.Phase) {
		h.broadcastPhaseComplete(phase)
	})

	go h.runTicker()
	return h
}

func (h *Handler) runTicker() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		phaseChanged := h.timer.Tick()
		if phaseChanged {
			h.broadcast()
		} else {
			status := h.timer.GetStatus()
			if status.IsRunning() {
				h.broadcast()
			}
		}
	}
}

func (h *Handler) broadcast() {
	h.subMu.RLock()
	defer h.subMu.RUnlock()

	status := h.timer.GetStatus()
	data := fmt.Sprintf("event: timer\ndata: %s\n\n", h.statusJSON(status))

	for ch := range h.subscribers {
		select {
		case ch <- data:
		default:
		}
	}
}

func (h *Handler) broadcastPhaseComplete(phase timer.Phase) {
	h.subMu.RLock()
	defer h.subMu.RUnlock()

	phaseStr := "focus"
	if phase == timer.PhaseBreak {
		phaseStr = "break"
	}
	data := fmt.Sprintf("event: phase-complete\ndata: {\"phase\":\"%s\"}\n\n", phaseStr)

	for ch := range h.subscribers {
		select {
		case ch <- data:
		default:
		}
	}
}

func (h *Handler) statusJSON(status timer.TimerStatus) string {
	data := map[string]interface{}{
		"time":       status.FormattedTime(),
		"phase":      string(status.Phase),
		"phaseLabel": status.PhaseLabel(),
		"state":      string(status.State),
		"mode":       string(status.Mode),
		"modeLabel":  status.ModeLabel(),
		"completed":  status.CompletedCount,
	}
	bytes, _ := json.Marshal(data)
	return string(bytes)
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	status := h.timer.GetStatus()
	component := templates.Index(status)
	templ.Handler(component).ServeHTTP(w, r)
}

func (h *Handler) SetMode(w http.ResponseWriter, r *http.Request) {
	mode := r.FormValue("mode")
	if mode != "" {
		h.timer.SetMode(timer.Mode(mode))
	}

	status := h.timer.GetStatus()
	component := templates.TimerDisplay(status)
	templ.Handler(component).ServeHTTP(w, r)
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	h.timer.Start()

	status := h.timer.GetStatus()
	component := templates.TimerDisplay(status)
	templ.Handler(component).ServeHTTP(w, r)
}

func (h *Handler) Pause(w http.ResponseWriter, r *http.Request) {
	h.timer.Pause()

	status := h.timer.GetStatus()
	component := templates.TimerDisplay(status)
	templ.Handler(component).ServeHTTP(w, r)
}

func (h *Handler) Reset(w http.ResponseWriter, r *http.Request) {
	h.timer.Reset()

	status := h.timer.GetStatus()
	component := templates.TimerDisplay(status)
	templ.Handler(component).ServeHTTP(w, r)
}

func (h *Handler) Events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	ch := make(chan string, 10)
	h.subMu.Lock()
	h.subscribers[ch] = struct{}{}
	h.subMu.Unlock()

	defer func() {
		h.subMu.Lock()
		delete(h.subscribers, ch)
		h.subMu.Unlock()
		close(ch)
	}()

	status := h.timer.GetStatus()
	fmt.Fprintf(w, "event: timer\ndata: %s\n\n", h.statusJSON(status))
	flusher.Flush()

	for {
		select {
		case data := <-ch:
			fmt.Fprint(w, data)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

func (h *Handler) TimerComponent(w http.ResponseWriter, r *http.Request) {
	status := h.timer.GetStatus()
	component := templates.TimerDisplay(status)
	templ.Handler(component).ServeHTTP(w, r)
}
