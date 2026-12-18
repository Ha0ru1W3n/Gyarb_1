package study

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"gyarb_1/internal/metering"
	"gyarb_1/internal/research"
)

type ExecutionSpec struct {
	TestHarness   string `json:"test_harness,omitempty"`
	TimeoutMillis int    `json:"timeout_ms,omitempty"`
}

const goImage = "golang:1.22-alpine"

var errTestOutputTooLarge = errors.New("grader output exceeded 64 KiB")

// Generated code is compiled and tested in a disposable Docker container.
func evaluate(ctx context.Context, code string, spec ExecutionSpec, requirements ...research.Requirement) (*metering.QualityScore, error) {
	score := &metering.QualityScore{}
	workDir, err := os.MkdirTemp("", "gyarb-evaluation-")
	if err != nil {
		return score, fmt.Errorf("create grading directory: %w", err)
	}
	defer func(path string) {
		_ = os.RemoveAll(path)
	}(workDir)
	if err := os.Chmod(workDir, 0o755); err != nil {
		return score, fmt.Errorf("set grading directory permissions: %w", err)
	}
	for name, content := range map[string]string{
		"go.mod":                "module grader\n\ngo 1.22\n",
		"submission/main.go":    code,
		"grader/grader_test.go": spec.TestHarness,
	} {
		path := filepath.Join(workDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return score, fmt.Errorf("create grading files: %w", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return score, fmt.Errorf("write grading file: %w", err)
		}
	}
	runCtx, cancelRun := context.WithTimeout(ctx, time.Duration(spec.TimeoutMillis)*time.Millisecond)
	defer cancelRun()
	args := []string{
		"run", "--rm", "--pull", "never", "--network", "none", "--read-only",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--pids-limit", "64",
		"--memory", "512m", "--cpus", "1", "--user", "65534:65534",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=256m", "-e", "GOCACHE=/tmp/go-cache", "-e", "GOPATH=/tmp/go", "-e", "GOMAXPROCS=1",
		"-v", workDir + ":/src:ro", "-w", "/src", goImage,
		"go", "test", "-vet=off", "-p=1", "-json", "./grader",
	}
	command := exec.CommandContext(runCtx, "docker", args...)
	var output cappedBuffer
	output.limit = 64 * 1024
	command.Stdout, command.Stderr = &output, &output
	if err := command.Run(); err != nil {
		if errors.Is(err, errTestOutputTooLarge) {
			return score, err
		}
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			return score, fmt.Errorf("run grader: %w", err)
		}
	}
	return gradeGoTests(output.buffer.Bytes(), requirements), nil
}

type goTestEvent struct {
	Action string `json:"Action"`
	Test   string `json:"Test"`
}

func gradeGoTests(output []byte, requirements []research.Requirement) *metering.QualityScore {
	checks := make(map[string]bool)
	for _, requirement := range requirements {
		checks[requirement.Value] = false
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var event goTestEvent
		if err := decoder.Decode(&event); err != nil {
			break
		}
		if _, wanted := checks[event.Test]; !wanted {
			continue
		}
		switch event.Action {
		case "pass", "fail":
			checks[event.Test] = event.Action == "pass"
		}
	}
	score := &metering.QualityScore{MaximumPoints: len(checks)}
	for _, passed := range checks {
		if passed {
			score.EarnedPoints++
		}
	}
	if score.MaximumPoints > 0 {
		score.Correctness = float64(score.EarnedPoints) / float64(score.MaximumPoints)
	}
	return score
}

type cappedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (w *cappedBuffer) Write(value []byte) (int, error) {
	originalLength := len(value)
	remaining := w.limit - w.buffer.Len()
	if remaining >= len(value) {
		_, _ = w.buffer.Write(value)
		return originalLength, nil
	}
	return 0, errTestOutputTooLarge
}
