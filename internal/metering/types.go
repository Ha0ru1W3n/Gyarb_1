package metering

// Usage is the token count returned by OpenAI for one completed request.
// These three numbers are all that the study needs for its token and price
// results.
type Usage struct {
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
	TotalTokens  int64 `json:"total_tokens"`
}

// QualityScore is the correctness score for a completed study run. It is used to calculate
// the overall correctness of a study's results.
type QualityScore struct {
	EarnedPoints  int     `json:"earned_points"`
	MaximumPoints int     `json:"maximum_points"`
	Correctness   float64 `json:"correctness"`
}

// CostEstimate records the configured price and the resulting estimate. The
// price is retained so each reported cost is explainable without a lookup.
type CostEstimate struct {
	InputPerMillion  float64 `json:"input_per_million_tokens"`
	OutputPerMillion float64 `json:"output_per_million_tokens"`
	TotalCost        float64 `json:"total_cost"`
}

// Record is one observation in the final study. Every field is used either to
// group the result, calculate a reported measure, or keep that run's code.
type Record struct {
	ID                 string        `json:"id"`
	StudyID            string        `json:"study_id"`
	TestCaseID         string        `json:"test_case_id"`
	ConfigurationID    string        `json:"configuration_id"`
	ConfigurationLabel string        `json:"configuration_label"`
	Repetition         int           `json:"repetition"`
	RunSequence        int           `json:"run_sequence"`
	RequestedModel     string        `json:"requested_model"`
	Temperature        *float64      `json:"temperature,omitempty"`
	ReasoningEffort    string        `json:"reasoning_effort,omitempty"`
	HTTPStatus         int           `json:"http_status"`
	DurationMillis     int64         `json:"duration_ms"`
	Usage              Usage         `json:"usage"`
	Quality            *QualityScore `json:"quality,omitempty"`
	Cost               *CostEstimate `json:"cost,omitempty"`
	OutputText         string        `json:"output_text,omitempty"`
}
