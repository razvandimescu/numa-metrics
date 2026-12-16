// Package serve exposes /metrics (Prometheus text), /drain (NDJSON cursor pull),
// and /healthz. When a token is set, every request must present it as a Bearer token.
package serve

import (
	"bufio"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/razvandimescu/numa-metrics/internal/state"
)

// CheckListen refuses to expose per-client DNS data off loopback without a token.
func CheckListen(addr, token string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || token != "" || host == "localhost" || net.ParseIP(host).IsLoopback() {
		return err
	}
	return fmt.Errorf("listen %s is not loopback: set AGENT_TOKEN", addr)
}

// New builds the router. session identifies this agent process so a
// draining consumer can detect a restart (seq resets to 0) and rewind safely.
func New(st *state.State, session, token string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		bw := bufio.NewWriter(w)
		st.WriteMetrics(bw)
		bw.Flush()
	})

	mux.HandleFunc("/drain", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseUint(r.URL.Query().Get("after"), 10, 64)
		max := 0
		if m := r.URL.Query().Get("max"); m != "" {
			if n, err := strconv.Atoi(m); err == nil {
				max = n
			}
		}
		w.Header().Set("X-Numa-Metrics-Session", session)
		w.Header().Set("Content-Type", "application/x-ndjson")
		bw := bufio.NewWriter(w)
		enc := json.NewEncoder(bw)
		for _, row := range st.RowsAfter(after, max) {
			if err := enc.Encode(row); err != nil {
				return
			}
		}
		bw.Flush()
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok session=%s\n", session)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
