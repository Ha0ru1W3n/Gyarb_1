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
	mu             sync.RWMutex
	path           string
	analysisPath   string
	records        []Record
	latestAnalysis json.RawMessage
	latestStudyID  string
}

type studyAnalysisRecord struct {
	StudyID  string          `json:"study_id"`
	Analysis json.RawMessage `json:"analysis"`
}

func OpenStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}
	s := &Store{path: path, analysisPath: path + ".study-analyses.jsonl"}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, s.loadStudyAnalyses()
	}
	if err != nil {
		return nil, fmt.Errorf("could not open metering store: %w", err)
	}
	defer func(f *os.File) { _ = f.Close() }(f)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		var r Record
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("cannot decode metering store: %w", err)
		}
		s.records = append(s.records, r)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cannot read metering store: %w", err)
	}
	if err := s.loadStudyAnalyses(); err != nil {
		return nil, err
	}
	return s, nil
}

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

func (s *Store) AppendAll(records []Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("cannot open metering store for append: %w", err)
	}
	encoder := json.NewEncoder(f)
	for _, record := range records {
		if err = encoder.Encode(record); err != nil {
			break
		}
	}
	closeErr := f.Close()
	if err != nil {
		return fmt.Errorf("cannot write metering record: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("cannot close metering store: %w", closeErr)
	}
	s.records = append(s.records, records...)
	return nil
}

func (s *Store) SaveStudyAnalysis(studyID string, analysis any) error {
	encoded, err := json.Marshal(analysis)
	if err != nil {
		return fmt.Errorf("encode study analysis: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.analysisPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open study analysis store: %w", err)
	}
	err = json.NewEncoder(f).Encode(studyAnalysisRecord{StudyID: studyID, Analysis: encoded})
	closeErr := f.Close()
	if err != nil {
		return fmt.Errorf("could not write study analysis: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("could not close study analysis store: %w", closeErr)
	}
	s.latestAnalysis = append(json.RawMessage(nil), encoded...)
	s.latestStudyID = studyID
	return nil
}

func (s *Store) LatestAnalysis(target any) bool {
	s.mu.RLock()
	encoded := append(json.RawMessage(nil), s.latestAnalysis...)
	s.mu.RUnlock()
	if len(encoded) == 0 {
		return false
	}
	return json.Unmarshal(encoded, target) == nil
}

func (s *Store) LatestRecords() []Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Record
	for _, r := range s.records {
		if r.StudyID == s.latestStudyID {
			out = append(out, r)
		}
	}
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
	return out
}
