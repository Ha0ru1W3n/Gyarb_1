package api

import (
	"net/http"

	"gyarb_1/internal/study"
)

// create a study
func (h *Handler) createStudy(w http.ResponseWriter, _ *http.Request) {
	//start the study
	state, err := h.studies.Start()
	//err checks
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	//write response
	writeJSON(w, http.StatusAccepted, state)
}

// gets all the studies, active or completed, our main get function.
func (h *Handler) getLatestStudy(w http.ResponseWriter, _ *http.Request) {
	//get latest study id
	state, ok := h.savedStudy()
	if !ok {
		writeError(w, http.StatusNotFound, "latest study not found")
		return
	}
	//return response
	writeJSON(w, http.StatusOK, state)
}

// getStudy fetches currently active in memory run
func (h *Handler) getStudy(w http.ResponseWriter, _ *http.Request) {
	//gets a run currently active
	state, ok := h.studies.Active()
	if !ok {
		writeError(w, http.StatusNotFound, "active study not found")
		return
	}
	//return result
	writeJSON(w, http.StatusOK, state)
}

func (h *Handler) savedStudy() (study.State, bool) {
	//tries to rebuild a completed studies state from data in the store
	records := h.store.LatestRecords()
	//if no, return false
	if len(records) == 0 {
		return study.State{}, false
	}
	var analysis study.Analysis
	//asks the store for the analysis associated with the id, pointer passes the address of the variable,
	//so JSON can be decoded and used
	if !h.store.LatestAnalysis(&analysis) {
		return study.State{}, false
	}
	return study.State{ID: analysis.StudyID, Status: "completed", PlannedRuns: len(records), CompletedRuns: len(records), SuccessfulRuns: len(records), Analysis: &analysis}, true
}
