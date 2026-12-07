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
	//the code that runs output to see if it works as expected
	TestHarness string `json:"test_harness,omitempty"`
	//time limit in ms
	TimeoutMillis int `json:"timeout_ms,omitempty"`
}

// docker image for golang
const goImage = "golang:1.22-alpine"

// size too large error
var errTestOutputTooLarge = errors.New("grader output exceeded 64 KiB")

func evaluate(ctx context.Context, code string, spec ExecutionSpec, requirements ...research.Requirement) (*metering.QualityScore, error) {
	//creates a quality score with all its numbers set to 0
	score := &metering.QualityScore{}
	//creates a temporary directory to run the code in isolation, and cleans it up after
	workDir, err := os.MkdirTemp("", "gyarb-evaluation-")
	if err != nil {
		return score, fmt.Errorf("create grading directory: %w", err)
	}
	defer func(path string) {
		_ = os.RemoveAll(path)
	}(workDir)
	//sets the permissions of the temporary directory
	if err := os.Chmod(workDir, 0o755); err != nil {
		return score, fmt.Errorf("set grading directory permissions: %w", err)
	}
	//create 3 files inside the temporary workspace
	for name, content := range map[string]string{
		"go.mod":                "module grader\n\ngo 1.22\n",
		"submission/main.go":    code,
		"grader/grader_test.go": spec.TestHarness,
	} {
		//the actual logic where it's built in the temporary workspace
		path := filepath.Join(workDir, name)
		//create parent directory if not already exist
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return score, fmt.Errorf("create grading files: %w", err)
		}
		//write file content to that path
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return score, fmt.Errorf("write grading file: %w", err)
		}
	}
	//we limit how long the test run can take,
	//we defer it to make sure the contexts resources are released when surrounding function returns
	runCtx, cancelRun := context.WithTimeout(ctx, time.Duration(spec.TimeoutMillis)*time.Millisecond)
	defer cancelRun()
	// a list of instructions for the docker command, we need it to start a container and run tests inside it
	args := []string{
		"run", "--rm", "--pull", "never", "--network", "none", "--read-only",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--pids-limit", "64",
		"--memory", "512m", "--cpus", "1", "--user", "65534:65534",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=256m", "-e", "GOCACHE=/tmp/go-cache", "-e", "GOPATH=/tmp/go", "-e", "GOMAXPROCS=1",
		"-v", workDir + ":/src:ro", "-w", "/src", goImage,
		"go", "test", "-vet=off", "-p=1", "-json", "./grader",
	}
	//creates a command that will be canceled if runCtx times out
	command := exec.CommandContext(runCtx, "docker", args...)
	//set return output size limit to avoid crashing backend
	var output cappedBuffer
	output.limit = 64 * 1024
	//output and error are sent to the same buffer
	command.Stdout, command.Stderr = &output, &output
	//run command
	if err := command.Run(); err != nil {
		if errors.Is(err, errTestOutputTooLarge) {
			return score, err
		}
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			return score, fmt.Errorf("run grader: %w", err)
		}
	}
	//grade the test results
	return gradeGoTests(output.buffer.Bytes(), requirements), nil
}

type goTestEvent struct {
	// Action says what happened to the test such as pass or fail
	Action string `json:"Action"`
	//the name of the Test
	Test string `json:"Test"`
}

func gradeGoTests(output []byte, requirements []research.Requirement) *metering.QualityScore {
	//maps each test by whether its passed
	checks := make(map[string]bool)
	//each test starts as false
	for _, requirement := range requirements {
		checks[requirement.Value] = false
	}
	//decode response
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		// a goTestEvent with the name of the test and fail or pass
		var event goTestEvent
		//decodes the next event
		if err := decoder.Decode(&event); err != nil {
			break
		}
		//only include tests we want, not other data that may have happened to get there
		if _, wanted := checks[event.Test]; !wanted {
			continue
		}
		//sets checks[event.Test] to true for a pass and false for a failure
		switch event.Action {
		case "pass", "fail":
			checks[event.Test] = event.Action == "pass"
		}
	}
	score := &metering.QualityScore{MaximumPoints: len(checks)}
	//loop adds one point for each test marked as passed
	for _, passed := range checks {
		if passed {
			score.EarnedPoints++
		}
	}
	//calculates score and returns it
	if score.MaximumPoints > 0 {
		score.Correctness = float64(score.EarnedPoints) / float64(score.MaximumPoints)
	}
	return score
}

// struct to limit size of output
type cappedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (w *cappedBuffer) Write(value []byte) (int, error) {
	//get length
	originalLength := len(value)
	//the amount of bytes that are left after the bytes already stored is subtracted
	remaining := w.limit - w.buffer.Len()
	//if we have margin
	if remaining >= len(value) {
		_, _ = w.buffer.Write(value)
		return originalLength, nil
	}
	//return error
	return 0, errTestOutputTooLarge
}
