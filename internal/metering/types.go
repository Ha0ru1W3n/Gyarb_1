package metering

type Usage struct {
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
	TotalTokens  int64 `json:"total_tokens"`
}

type QualityScore struct {
	EarnedPoints  int     `json:"earned_points"`
	MaximumPoints int     `json:"maximum_points"`
	Correctness   float64 `json:"correctness"`
}

type CostEstimate struct {
	InputPerMillion  float64 `json:"input_per_million_tokens"`
	OutputPerMillion float64 `json:"output_per_million_tokens"`
	TotalCost        float64 `json:"total_cost"`
}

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
