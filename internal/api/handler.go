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

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /v1/studies", h.createStudy)
	mux.HandleFunc("GET /v1/studies/latest", h.getLatestStudy)
	mux.HandleFunc("GET /v1/studies/active", h.getStudy)
	return mux
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "api_key_configured": h.client.APIKey != ""})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	_ = enc.Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
