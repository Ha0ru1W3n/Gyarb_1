package study

import (
	"sort"

	"gyarb_1/internal/metering"
	"gyarb_1/internal/research"
)

// NumericStats summarizes one measurement across all runs in a configuration.
// Sum is the total; Average is the value per run.
type NumericStats struct {
	Sum     float64 `json:"sum"`
	Average float64 `json:"average"`
}

// GroupAnalysis summarizes the results of a single test case across all runs in a configuration.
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

// Analysis holds the studyID and slices of GroupAnalysis
type Analysis struct {
	StudyID string          `json:"study_id"`
	Groups  []GroupAnalysis `json:"groups"`
}

// Analyze treats the entire thing as groups, keys and tokens. tokens are just snippets of Go code,
// groups are records of the same configuration and test case, E.G 15 records per group in this config.
// keys are the unique identifiers for each group, a label if you will, consisting of the ID of each record
// TestCaseID and ConfigurationID, for example "gpt-high"+"\x00"+"rate-limiter" is one key
func Analyze(studyID string, records []metering.Record) Analysis {
	//Starts an analysis with given ID
	analysis := Analysis{StudyID: studyID}
	grouped := make(map[string][]metering.Record)
	//groups records by config id and test case id.
	for _, record := range records {
		key := record.ConfigurationID + "\x00" + record.TestCaseID
		grouped[key] = append(grouped[key], record)
	}
	//copies the maps keys into the keys slice
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	//immediately sorted afterward in ascending lexicographic order
	sort.Strings(keys)
	//this builds final list of group summaries in a consistent order
	for _, key := range keys {
		group := analyzeGroup(grouped[key])
		analysis.Groups = append(analysis.Groups, group)
	}
	return analysis
}

// analyzeGroup takes a slice of records and returns a
// GroupAnalysis struct summarizing the results of a single test case across all runs in a configuration.
func analyzeGroup(records []metering.Record) GroupAnalysis {
	first := records[0]
	//assign to result the parameter values of the first index of records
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
	//
	for _, record := range records {
		//save output text for similarity comparison
		similarityRecords = append(similarityRecords, research.SimilarityRecord{OutputText: record.OutputText})
		//collects the runs quality score and earned points
		correctness = append(correctness, record.Quality.Correctness)
		grades = append(grades, float64(record.Quality.EarnedPoints))
		//collects how long the run took
		latency = append(latency, float64(record.DurationMillis))
		//collects amount of tokens used
		total = append(total, float64(record.Usage.TotalTokens))
		//collects total cost
		cost = append(cost, record.Cost.TotalCost)
	}
	//numericStats calculates sum and average for all of these, and then group summary is returned
	result.Correctness, result.Points = numericStats(correctness), numericStats(grades)
	result.Jaccard = research.Jaccard(similarityRecords)
	result.LatencyMillis = numericStats(latency)
	result.TotalTokens, result.EstimatedCost = numericStats(total), numericStats(cost)
	return result
}

// numericStats returns sum and average of any given param
func numericStats(values []float64) NumericStats {
	//avoid division by 0
	if len(values) == 0 {
		return NumericStats{}
	}
	result := NumericStats{}
	//calculate sum
	for _, value := range values {
		result.Sum += value
	}
	//calculate average
	result.Average = result.Sum / float64(len(values))
	return result
}
