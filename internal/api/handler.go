package api

import (
	"encoding/json"
	"net/http"

	"gyarb_1/internal/metering"
	"gyarb_1/internal/openai"
	"gyarb_1/internal/study"
)

type Handler struct {
	client  *openai.Client
	store   *metering.Store
	studies *study.Manager
}

func NewHandler(client *openai.Client, store *metering.Store) *Handler {
	return &Handler{client: client, store: store, studies: study.NewManager(client, store)}
}

// Routes here is our routes, using mux which is stdlib
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	//health route
	mux.HandleFunc("GET /health", h.health)
	//creates study
	mux.HandleFunc("POST /v1/studies", h.createStudy)
	//get latest study for app restart
	mux.HandleFunc("GET /v1/studies/latest", h.getLatestStudy)
	//get active study for progress report
	mux.HandleFunc("GET /v1/studies/active", h.getStudy)
	return mux
}

// just checks server health, route at GET /health endpoint
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "api_key_configured": h.client.APIKey != ""})
}

// helps send http response
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	//just JSON encoding, converting simple go values into JSON
	enc := json.NewEncoder(w)
	_ = enc.Encode(value)
}

// helps send errors in a consistent format
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
