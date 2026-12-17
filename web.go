package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 13480

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara1348", "porta": portaPadrao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, Demo())
	})
	mux.HandleFunc("/api/explore", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST only"})
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1_000_001))
		if err != nil || len(raw) > 1_000_000 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "request body too large (max 1 MB)"})
			return
		}
		result, err := parseExplore(raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	return mux
}

// parseExplore accepts {"credits":[...],"from":...,"to":...} or a bare array.
func parseExplore(raw []byte) (Result, error) {
	var req exploreRequest
	if err := json.Unmarshal(raw, &req); err == nil && req.Credits != nil {
		return Explore(req.Credits, req.From, req.To)
	}
	var credits []Credit
	if err := json.Unmarshal(raw, &credits); err != nil {
		return Result{}, fmt.Errorf("request body must be {credits:[...]} or a bare array")
	}
	return Explore(credits, "", "")
}

func serve() error {
	fmt.Printf("ARA 1348 Theatre Explorer 1.0.0 at http://127.0.0.1:%d/ (local only)\n", portaPadrao)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", portaPadrao), handler())
}
