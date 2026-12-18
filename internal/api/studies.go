package api

import (
	"net/http"

	"gyarb_1/internal/study"
)

func (h *Handler) createStudy(w http.ResponseWriter, _ *http.Request) {
	state, err := h.studies.Start()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, state)
}

func (h *Handler) getLatestStudy(w http.ResponseWriter, _ *http.Request) {
	state, ok := h.savedStudy()
	if !ok {
		writeError(w, http.StatusNotFound, "latest study not found")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handler) getStudy(w http.ResponseWriter, _ *http.Request) {
	state, ok := h.studies.Active()
	if !ok {
		writeError(w, http.StatusNotFound, "active study not found")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handler) savedStudy() (study.State, bool) {
	records := h.store.LatestRecords()
	if len(records) == 0 {
		return study.State{}, false
	}
	var analysis study.Analysis
	if !h.store.LatestAnalysis(&analysis) {
		return study.State{}, false
	}
	return study.State{ID: analysis.StudyID, Status: "completed", PlannedRuns: len(records), CompletedRuns: len(records), SuccessfulRuns: len(records), Analysis: &analysis}, true
}
