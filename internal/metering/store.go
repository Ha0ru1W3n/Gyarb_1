package metering

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type Store struct {
	//makes sure read and write can't happen concurrently,
	//readers blocks writers and vice versa
	mu sync.RWMutex
	//where individual run data is saved
	path string
	//where all the already summarized and presentable results are saved
	analysisPath string
	//all run records currently in memory
	records []Record
	//saved final analysis JSON for the latest completed study
	latestAnalysis json.RawMessage
	latestStudyID  string
}

type studyAnalysisRecord struct {
	//the id of an entire 180-run study in this config,
	//analysis is also the entire 180 runs, but summarized into 12 groups
	StudyID  string          `json:"study_id"`
	Analysis json.RawMessage `json:"analysis"`
}

func OpenStore(path string) (*Store, error) {
	//Create new directory for results storage, normal admin read write and execute permissions (0o755)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}
	s := &Store{path: path, analysisPath: path + ".study-analyses.jsonl"}
	f, err := os.Open(path)
	//general error checks
	if errors.Is(err, os.ErrNotExist) {
		//if it doesn't exist we load the newly created s, and the result of s.loadStudyAnalyses()
		return s, s.loadStudyAnalyses()
	}
	if err != nil {
		return nil, fmt.Errorf("could not open metering store: %w", err)
	}
	//defer closing
	defer func(f *os.File) { _ = f.Close() }(f)
	scanner := bufio.NewScanner(f)
	//scanning and appending records for previous runs, if empty loadStudyAnalyses() happens
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		var r Record
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("cannot decode metering store: %w", err)
		}
		s.records = append(s.records, r)
	}
	//error handling
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cannot read metering store: %w", err)
	}
	if err := s.loadStudyAnalyses(); err != nil {
		return nil, err
	}
	return s, nil
}

// same function but for loading previous analysis results without having to recalculate
func (s *Store) loadStudyAnalyses() error {
	f, err := os.Open(s.analysisPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to open study analysis store: %w", err)
	}
	defer func(f *os.File) { _ = f.Close() }(f)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 32*1024*1024)
	for scanner.Scan() {
		var record studyAnalysisRecord
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			return fmt.Errorf("failed to decode study analysis store: %w", err)
		}
		s.latestAnalysis = append(json.RawMessage(nil), record.Analysis...)
		s.latestStudyID = record.StudyID
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read study analysis store: %w", err)
	}
	return nil
}

// AppendAll appends all 180 records for this config
func (s *Store) AppendAll(records []Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	//open path for writing
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("cannot open metering store for append: %w", err)
	}
	//create encoder for writing records
	encoder := json.NewEncoder(f)
	//append to the store file
	for _, record := range records {
		if err = encoder.Encode(record); err != nil {
			break
		}
	}
	//close file after writing
	closeErr := f.Close()
	if err != nil {
		return fmt.Errorf("cannot write metering record: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("cannot close metering store: %w", closeErr)
	}
	//append to in-memory records
	s.records = append(s.records, records...)
	return nil
}

// SaveStudyAnalysis saves an analysis from a study
func (s *Store) SaveStudyAnalysis(studyID string, analysis any) error {
	//turn into json
	encoded, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("encode study analysis: %w", err)
	}
	//lock and unlock (defer)
	s.mu.Lock()
	defer s.mu.Unlock()
	//open store
	f, err := os.OpenFile(s.analysisPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open study analysis store: %w", err)
	}
	//write to store
	err = json.NewEncoder(f).Encode(studyAnalysisRecord{StudyID: studyID, Analysis: encoded})
	//close after writing
	closeErr := f.Close()
	if err != nil {
		return fmt.Errorf("could not write study analysis: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("could not close study analysis store: %w", closeErr)
	}
	//for immediate access, store the latest analysis in memory
	s.latestAnalysis = append(json.RawMessage(nil), encoded...)
	s.latestStudyID = studyID
	return nil
}

func (s *Store) LatestAnalysis(target any) bool {
	//read lock and unlock
	s.mu.RLock()
	//copy to memory for immediate use
	encoded := append(json.RawMessage(nil), s.latestAnalysis...)
	s.mu.RUnlock()
	//in this case there is no latest analysis
	if len(encoded) == 0 {
		return false
	}
	//otherwise return as normal
	return json.Unmarshal(encoded, target) == nil
}

// LatestRecords gets persisted records from the latest completed study.
func (s *Store) LatestRecords() []Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	//if the study ID matches the asked for id, it is appended to out.
	var out []Record
	for _, r := range s.records {
		if r.StudyID == s.latestStudyID {
			out = append(out, r)
		}
	}
	//sorting logic, by configuration id alphabetically, then by test case id alphabetically,
	//then by repetition numerically, then by run sequence numerically
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		if left.ConfigurationID != right.ConfigurationID {
			return left.ConfigurationID < right.ConfigurationID
		}
		if left.TestCaseID != right.TestCaseID {
			return left.TestCaseID < right.TestCaseID
		}
		if left.Repetition != right.Repetition {
			return left.Repetition < right.Repetition
		}
		return left.RunSequence < right.RunSequence
	})
	//return output
	return out
}
