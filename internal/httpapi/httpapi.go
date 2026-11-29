// Package httpapi exposes the shared feed two ways over net/http:
//   - REST poll:  GET /api/latest   (the client asks; a request)
//   - SSE push:   GET /api/sse      (the server pushes; a stream)
//
// Same source, two very different shapes. That's the whole talk.
package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/StefanSolves/request-or-stream/internal/feed"
)

// Handler returns an http.Handler serving the REST endpoint, the SSE endpoint,
// and the static web UI from dir.
func Handler(f *feed.Feed, webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/latest", restLatest(f))
	mux.HandleFunc("/api/sse", sse(f))
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}

// restLatest is the REQUEST side: one call, one answer, then the connection is
// done. The client has to poll to find out what changed.
func restLatest(f *feed.Feed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(struct {
			feed.Reading
			ServedUnixMs int64 `json:"servedUnixMs"`
		}{
			Reading:      f.Latest(),
			ServedUnixMs: time.Now().UnixMilli(),
		})
	}
}

// sse is the STREAM side: one long-lived connection, the server writes a new
// event every time the feed produces one. No polling.
func sse(f *feed.Feed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Connection", "keep-alive")

		ch, cancel := f.Subscribe()
		defer cancel()

		enc := json.NewEncoder(w)
		for {
			select {
			case <-r.Context().Done():
				return
			case reading, open := <-ch:
				if !open {
					return
				}
				// SSE frame: "data: {json}\n\n"
				if _, err := w.Write([]byte("data: ")); err != nil {
					return
				}
				if err := enc.Encode(reading); err != nil {
					return
				}
				if _, err := w.Write([]byte("\n")); err != nil {
					return
				}
				flusher.Flush()
			}
		}
	}
}
