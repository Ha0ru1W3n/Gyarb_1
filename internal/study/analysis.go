package study

import (
	"sort"

	"gyarb_1/internal/metering"
	"gyarb_1/internal/research"
)

type NumericStats struct {
	Sum     float64 `json:"sum"`
	Average float64 `json:"average"`
}

type GroupAnalysis struct {
	TestCaseID         string                  `json:"test_case_id"`
	ConfigurationLabel string                  `json:"configuration_label"`
	Model              string                  `json:"model"`
	Temperature        *float64                `json:"temperature,omitempty"`
	ReasoningEffort    string                  `json:"reasoning_effort,omitempty"`
	Runs               int                     `json:"runs"`
	Correctness        NumericStats            `json:"correctness"`
	Points             NumericStats            `json:"points"`
	Jaccard            research.JaccardSummary `json:"jaccard"`
	LatencyMillis      NumericStats            `json:"latency_ms"`
	TotalTokens        NumericStats            `json:"total_tokens"`
	EstimatedCost      NumericStats            `json:"estimated_cost"`
	TokenPricing       *metering.CostEstimate  `json:"token_pricing,omitempty"`
}

type Analysis struct {
	StudyID string          `json:"study_id"`
	Groups  []GroupAnalysis `json:"groups"`
}

func Analyze(studyID string, records []metering.Record) Analysis {
	analysis := Analysis{StudyID: studyID}
	grouped := make(map[string][]metering.Record)
	for _, record := range records {
		key := record.ConfigurationID + "\x00" + record.TestCaseID
		grouped[key] = append(grouped[key], record)
	}
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		group := analyzeGroup(grouped[key])
		analysis.Groups = append(analysis.Groups, group)
	}
	return analysis
}

func analyzeGroup(records []metering.Record) GroupAnalysis {
	first := records[0]
	result := GroupAnalysis{
		TestCaseID:         first.TestCaseID,
		ConfigurationLabel: first.ConfigurationLabel, Model: first.RequestedModel,
		Temperature: first.Temperature, ReasoningEffort: first.ReasoningEffort, Runs: len(records),
	}
	pricing := *first.Cost
	pricing.TotalCost = 0
	result.TokenPricing = &pricing
	var correctness, grades, latency, total, cost []float64
	var similarityRecords []research.SimilarityRecord
	for _, record := range records {
		similarityRecords = append(similarityRecords, research.SimilarityRecord{OutputText: record.OutputText})
		correctness = append(correctness, record.Quality.Correctness)
		grades = append(grades, float64(record.Quality.EarnedPoints))
		latency = append(latency, float64(record.DurationMillis))
		total = append(total, float64(record.Usage.TotalTokens))
		cost = append(cost, record.Cost.TotalCost)
	}
	result.Correctness, result.Points = numericStats(correctness), numericStats(grades)
	result.Jaccard = research.Jaccard(similarityRecords)
	result.LatencyMillis = numericStats(latency)
	result.TotalTokens, result.EstimatedCost = numericStats(total), numericStats(cost)
	return result
}

func numericStats(values []float64) NumericStats {
	if len(values) == 0 {
		return NumericStats{}
	}
	result := NumericStats{}
	for _, value := range values {
		result.Sum += value
	}
	result.Average = result.Sum / float64(len(values))
	return result
}
