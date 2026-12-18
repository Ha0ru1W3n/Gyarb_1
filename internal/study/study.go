package study

import (
	"context"
	"errors"
	"fmt"
	"gyarb_1/internal/metering"
	"gyarb_1/internal/openai"
	"gyarb_1/internal/research"
	"sync"
	"time"
)

type Pricing struct {
	InputPerMillionTokens  float64 `json:"input_per_million_tokens"`
	OutputPerMillionTokens float64 `json:"output_per_million_tokens"`
}

type Configuration struct {
	ID              string   `json:"id"`
	Label           string   `json:"label"`
	Model           string   `json:"model"`
	Temperature     *float64 `json:"temperature,omitempty"`
	ReasoningEffort string   `json:"reasoning_effort,omitempty"`
	Pricing         Pricing  `json:"pricing"`
}

type TestCase struct {
	ID           string
	GPT41Prompt  string
	SolPrompt    string
	Requirements []research.Requirement
	Execution    ExecutionSpec
}

type studyPlan struct {
	repetitions    int
	testCases      []TestCase
	configurations []Configuration
}

type State struct {
	ID             string    `json:"id"`
	Status         string    `json:"status"`
	PlannedRuns    int       `json:"planned_runs"`
	CompletedRuns  int       `json:"completed_runs"`
	SuccessfulRuns int       `json:"successful_runs"`
	Error          string    `json:"error,omitempty"`
	Analysis       *Analysis `json:"analysis,omitempty"`
}

type Manager struct {
	mu     sync.RWMutex
	state  *State
	client *openai.Client
	store  *metering.Store
}

func NewManager(client *openai.Client, store *metering.Store) *Manager {
	return &Manager{client: client, store: store}
}

func (m *Manager) Start() (State, error) {
	prepared := fixedStudy()
	state := &State{
		ID: newStudyID(), Status: "planned",
		PlannedRuns: prepared.repetitions * len(prepared.testCases) * len(prepared.configurations),
	}
	m.mu.Lock()
	if m.state != nil && (m.state.Status == "planned" || m.state.Status == "running") {
		m.mu.Unlock()
		return State{}, errors.New("a study is already running")
	}
	m.state = state
	initial := cloneState(state)
	m.mu.Unlock()
	go m.run(context.Background(), state.ID, prepared)
	return initial, nil
}

func (m *Manager) Active() (State, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.state == nil || (m.state.Status != "planned" && m.state.Status != "running") {
		return State{}, false
	}
	return cloneState(m.state), true
}

func (m *Manager) run(ctx context.Context, id string, request studyPlan) {
	m.update(id, func(state *State) {
		state.Status = "running"
	})
	sequence := 0
	records := make([]metering.Record, 0, request.repetitions*len(request.testCases)*len(request.configurations))
	for repetition := 1; repetition <= request.repetitions; repetition++ {
		for _, testCase := range request.testCases {
			for _, configuration := range request.configurations {
				sequence++
				record, err := m.runOne(ctx, id, repetition, sequence, testCase, configuration)
				if err != nil {
					m.fail(id, err)
					return
				}
				records = append(records, record)
				m.update(id, func(state *State) {
					state.CompletedRuns++
					state.SuccessfulRuns++
				})
			}
		}
	}
	if err := m.store.AppendAll(records); err != nil {
		m.fail(id, err)
		return
	}
	analysis := Analyze(id, records)
	if err := m.store.SaveStudyAnalysis(id, analysis); err != nil {
		m.fail(id, err)
		return
	}
	m.update(id, func(state *State) {
		state.Status = "completed"
		state.Analysis = &analysis
	})
}

func (m *Manager) runOne(ctx context.Context, id string, repetition, sequence int, testCase TestCase, configuration Configuration) (metering.Record, error) {
	call := buildCall(testCase, configuration)
	record, err := m.client.CreateResponse(ctx, call)
	if err != nil {
		return metering.Record{}, err
	}
	record.ID = fmt.Sprintf("%s-%d", id, sequence)
	record.StudyID = id
	record.TestCaseID = testCase.ID
	record.ConfigurationID = configuration.ID
	record.ConfigurationLabel, record.Repetition, record.RunSequence = configuration.Label, repetition, sequence
	code := research.ExtractGoCode(record.OutputText)
	record.Quality, err = evaluate(ctx, code, testCase.Execution, testCase.Requirements...)
	if err != nil {
		return metering.Record{}, err
	}
	record.Cost = estimateCost(record.Usage, configuration.Pricing)
	return record, nil
}

func buildCall(testCase TestCase, configuration Configuration) openai.ResponseRequest {
	call := openai.ResponseRequest{Model: configuration.Model, Store: boolPointer(false), ServiceTier: "default"}
	prompt := testCase.SolPrompt
	if configuration.Temperature != nil {
		prompt = testCase.GPT41Prompt
	}
	call.Input = prompt
	call.Temperature = configuration.Temperature
	if configuration.Temperature == nil {
		call.Reasoning = &openai.Reasoning{Effort: configuration.ReasoningEffort}
	}
	call.Instructions = research.BuildInstructions(testCase.Requirements)
	return call
}

func estimateCost(usage metering.Usage, pricing Pricing) *metering.CostEstimate {
	perMillion := func(tokens int64, rate float64) float64 { return float64(tokens) * rate / 1_000_000 }
	result := &metering.CostEstimate{
		InputPerMillion:  pricing.InputPerMillionTokens,
		OutputPerMillion: pricing.OutputPerMillionTokens,
	}
	result.TotalCost = perMillion(usage.InputTokens, pricing.InputPerMillionTokens) + perMillion(usage.OutputTokens, pricing.OutputPerMillionTokens)
	return result
}

func (m *Manager) update(id string, apply func(*State)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != nil && m.state.ID == id {
		apply(m.state)
	}
}

func (m *Manager) fail(id string, err error) {
	m.update(id, func(state *State) {
		state.Status = "failed"
		state.Error = err.Error()
	})
}

func cloneState(state *State) State {
	return *state
}

func newStudyID() string {
	return fmt.Sprintf("study_%d", time.Now().UnixNano())
}
