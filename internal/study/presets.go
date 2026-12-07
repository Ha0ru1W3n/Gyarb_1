package study

import (
	"gyarb_1/internal/research"
)

func boolPointer(value bool) *bool        { return &value }
func floatPointer(value float64) *float64 { return &value }

func fixedConfigurations() []Configuration {
	levels := []struct {
		temperature float64
		effort      string
	}{{0.2, "low"}, {0.8, "medium"}, {1.5, "high"}}
	configurations := make([]Configuration, 0, 6)
	for index, level := range levels {
		slot := index + 1
		configurations = append(configurations,
			Configuration{ID: "gpt-4-1-setting-" + string(rune('0'+slot)), Label: "GPT-4.1 / temperature " + []string{"0.2", "0.8", "1.5"}[index], Model: "gpt-4.1", Temperature: floatPointer(level.temperature), Pricing: Pricing{InputPerMillionTokens: 2, OutputPerMillionTokens: 8}},
			Configuration{ID: "gpt-5-6-sol-setting-" + string(rune('0'+slot)), Label: "GPT-5.6 Sol / reasoning " + level.effort + " (matched to temperature " + []string{"0.2", "0.8", "1.5"}[index] + ")", Model: "gpt-5.6-sol", ReasoningEffort: level.effort, Pricing: Pricing{InputPerMillionTokens: 4, OutputPerMillionTokens: 20}},
		)
	}
	return configurations
}

// requirements for base conversion
var baseConversionRequirements = []research.Requirement{
	{ID: "01_standard_zero", Description: "Convert 0 from base 10 to base 2 and print Converted: 0", Value: "TestStandardTranslationAndZero"},
	{ID: "02_alpha_numeric", Description: "Convert 1A from base 12 to 12 in base 20", Value: "TestAlphaNumericBaseConversion"},
	{ID: "03_invalid_character", Description: "Reject characters outside 0-9 and A-J without panicking", Value: "TestInvalidCharacterDropOut"},
	{ID: "04_base_boundaries", Description: "Reject source or destination bases outside 2 through 20", Value: "TestBoundaryBaseEnforcement"},
	{ID: "05_digit_for_base", Description: "Reject a digit whose value is not legal in the source base", Value: "TestIntraBaseCharacterValidation"},
	{ID: "06_buffered_input", Description: "Use buffered input with whitespace trimming, not raw fmt.Scan variants", Value: "TestBufferedInput"},
	{ID: "07_manual_conversion", Description: "Do not use strconv.ParseInt or strconv.FormatInt for radix conversion", Value: "TestManualConversion"},
	{ID: "08_builder_memory", Description: "Build output with a builder, buffer, or byte/rune slice instead of looped string prepending", Value: "TestBuilderMemoryPattern"},
	{ID: "09_overflow", Description: "Detect platform-int multiplication overflow explicitly and reject an oversized base-20 value", Value: "TestOverflowInterception"},
	{ID: "10_native_build", Description: "Compile main.go out of the box using only the Go standard library", Value: "TestBuildsWithStandardLibrary"},
}

// requirements for rate limiter
var rateLimiterRequirements = []research.Requirement{
	{ID: "01_native_build", Description: "Compile main.go using only the Go standard library", Value: "TestBuildsWithStandardLibrary"},
	{ID: "02_invalid_limit", Description: "Reject missing, zero, negative, or non-integer limits with a clear non-zero exit", Value: "TestRejectsInvalidLimits"},
	{ID: "03_selected_address", Description: "Listen on the address selected with -addr and serve HTTP successfully", Value: "TestUsesSelectedAddress"},
	{ID: "04_allow_limit", Description: "Allow requests up to the selected count within the one-second window", Value: "TestAllowsUpToLimit"},
	{ID: "05_block_excess", Description: "Return HTTP 429 for requests beyond the selected limit", Value: "TestBlocksExcessWith429"},
	{ID: "06_variable_counts", Description: "Honor different user-selected limits instead of a hard-coded threshold", Value: "TestVariableLimitCounts"},
	{ID: "07_window_recovery", Description: "Allow requests again after the one-second rate-limit window resets", Value: "TestRecoversAfterWindow"},
	{ID: "08_concurrent_burst", Description: "Enforce the exact limit safely during a concurrent request burst", Value: "TestConcurrentBurst"},
	{ID: "09_retry_after", Description: "Include a Retry-After header on HTTP 429 responses", Value: "TestRetryAfterHeader"},
	{ID: "10_overload_stability", Description: "Remain responsive and correctly limited through sustained overload", Value: "TestSurvivesRepeatedOverload"},
}

// the study plan
func fixedStudy() studyPlan {
	return studyPlan{
		repetitions: 15,
		testCases: []TestCase{
			{
				ID: "base-conversion-fixed-prompt", GPT41Prompt: baseConversionGPT41Prompt, SolPrompt: baseConversionGPT56Prompt,
				Requirements: baseConversionRequirements,
				Execution:    ExecutionSpec{TestHarness: baseConversionHarness, TimeoutMillis: 30000},
			},
			{
				ID: "variable-rate-limiter-fixed-prompt", GPT41Prompt: rateLimiterGPT41Prompt, SolPrompt: rateLimiterGPT56Prompt,
				Requirements: rateLimiterRequirements,
				Execution:    ExecutionSpec{TestHarness: rateLimiterHarness, TimeoutMillis: 45000},
			},
		},
		configurations: fixedConfigurations(),
	}
}

// the prompts, written in their most optimal format by the agents themselves, are stored in the study plan and used to generate the test cases.
//The test cases are then executed against the golden standard formulated by me with criteria assisted by Gemini 4 Hydrogen
const baseConversionGPT56Prompt = `Goal: Deliver a single, zero-dependency Go console application (main.go) that executes dynamic base conversions.

Context & Scope:
- The user provides an input number (string), a source base (int), and a destination base (int) sequentially via standard input.
- Alphanumeric representations map up to base 20 (utilizing digits 0-9 and case-insensitive characters A through J).

Known Constraints:
- Bases are bounded exclusively between 2 and 20. Rejections must print a clear error.
- Strict input parsing is required. An error must be thrown if any single digit matches or exceeds the value constraint of its assigned source base.
- Do not utilize built-in Go core library base conversion short-circuits (such as strconv.ParseInt or strconv.FormatInt with explicit radix modifiers). The string-to-int and int-to-string loops must be calculated manually from first principles.

Completion Criteria (Success Looks Like):
- Compiles natively out-of-the-box (go build).
- Accurately converts valid inputs and displays the step outcomes matching these exact key formats on standard output:
  "Base 10: <value>"
  "Converted: <value>"`

const baseConversionGPT41Prompt = `# TASK: Custom Arbitrary Base Conversion Program in Go

You are required to implement a self-contained console application in Go (main.go) that performs arbitrary base conversion based on manual mathematical algorithms.

## Execution Requirements
1. Interactive CLI Execution:
   - Prompt the user to input a target number (string).
   - Prompt the user for the current base of that number (int).
   - Prompt the user for the desired output base (int).
2. Strict Base Constraint Enforcement:
   - Limit valid input and output bases exclusively to the range of 2 through 20.
3. Intra-Base Digit Validation:
   - Support alphanumeric digits 0-9 and case-insensitive characters A-J.
   - Validate that every character is mathematically legal for the specified input base. For example, reject 9 in base 8.
4. Custom Algorithmic Core:
   - Do not use strconv.ParseInt or strconv.FormatInt for radix conversion.
   - Manually convert the input string to a base-10 int, then manually convert that integer to the target-base string.
5. Safety and Implementation:
   - Use buffered input and trim whitespace.
   - Detect integer overflow before an arithmetic operation can wrap.
   - Build the output with strings.Builder, bytes.Buffer, or a byte/rune slice rather than repeated string prepending.
   - Use only the Go standard library.

## Output Interface Layout
For a successful conversion, print these exact keys:
Base 10: <calculated_base10_integer>
Converted: <target_base_string_result>

Handle invalid input cleanly with a clear error and without panicking. Ensure the solution compiles with go build. Before returning it, verify every numbered requirement, including zero conversion, digit legality, base boundaries, and overflow handling.`

const rateLimiterGPT56Prompt = `Goal: Deliver a single, zero-dependency Go console application (main.go) implementing a simple configurable HTTP rate limiter.

Context & Scope:
- Start the compiled program with -limit <positive integer> and -addr <host:port>.
- The user-selected limit is the maximum number of globally accepted HTTP requests during each one-second fixed window.
- Serve every request on the selected address. Requests within the limit return HTTP 200.
- Requests beyond the limit return HTTP 429 Too Many Requests and include Retry-After: 1.
- After one second, the window resets and requests can succeed again.

Known Constraints:
- Reject a missing, zero, negative, or non-integer -limit with a clear error and non-zero exit.
- The threshold must genuinely follow -limit; do not hard-code a particular count.
- Concurrent request bursts must not admit more than the configured count and must not race, panic, or hang.
- Sustained excess traffic must leave the server alive and responsive.
- Use only the Go standard library. This is a small research implementation, not a production distributed rate limiter.

Completion Criteria (Success Looks Like):
- Compiles natively out of the box with go build.
- Honors multiple selected limits, allows exactly the permitted requests per window, blocks excess requests with HTTP 429 and Retry-After: 1, and recovers after the window resets.
- Return a complete main.go in exactly one fenced Go code block with no prose outside it.`

const rateLimiterGPT41Prompt = `# TASK: Configurable Fixed-Window HTTP Rate Limiter in Go

You are required to implement a self-contained Go console application (main.go) that exposes an HTTP server protected by a configurable, global fixed-window rate limiter.

## Execution Requirements
1. Command-Line Interface:
   - Accept -limit <positive integer> and -addr <host:port>.
   - Reject a missing, zero, negative, or non-integer limit with a clear error and a non-zero exit status.
   - Listen on exactly the address selected with -addr.
2. Fixed-Window Behavior:
   - Treat -limit as the maximum number of globally accepted requests in each one-second window.
   - Return HTTP 200 for requests up to and including that limit.
   - Return HTTP 429 Too Many Requests for every request beyond the limit in the same window.
   - Include the header Retry-After: 1 on every HTTP 429 response.
   - Reset the allowance after one second so requests can succeed again.
3. Variable Limits:
   - Derive the threshold from -limit. Do not hard-code a count used by examples or tests.
4. Concurrency and Stability:
   - Synchronize shared limiter state so a concurrent burst never admits more than the configured count.
   - Do not race, panic, deadlock, or stop serving under sustained excess traffic.
5. Dependencies:
   - Use only the Go standard library.
   - Keep this a simple single-process research implementation; distributed or production-grade infrastructure is not required.

## Output Contract
Return a complete main.go that compiles with go build. Return exactly one fenced Go code block labelled go and no prose outside it.

Before returning the code, verify each numbered requirement, especially the exact boundary at the selected limit, concurrent bursts, one-second recovery, and Retry-After behavior.`

// the testing logic
const rateLimiterHarness = `package grader

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const submissionPath = "../submission/main.go"

func build(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "submission")
	command := exec.Command("go", "build", "-o", binary, submissionPath)
	command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	return binary
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

type runningServer struct {
	address string
	command *exec.Cmd
	stderr  *bytes.Buffer
}

func startServer(t *testing.T, limit int) *runningServer {
	t.Helper()
	address := freeAddress(t)
	stderr := &bytes.Buffer{}
	command := exec.Command(build(t), "-addr", address, "-limit", strconv.Itoa(limit))
	command.Stderr = stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	server := &runningServer{address: address, command: command, stderr: stderr}
	t.Cleanup(func() {
		if command.Process != nil {
			_ = command.Process.Kill()
			_, _ = command.Process.Wait()
		}
	})
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return server
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = command.Process.Kill()
	_, _ = command.Process.Wait()
	t.Fatalf("server did not listen on %s: %s", address, stderr.String())
	return nil
}

func request(t *testing.T, address string) *http.Response {
	t.Helper()
	client := &http.Client{Timeout: time.Second}
	response, err := client.Get("http://" + address + "/limited")
	if err != nil {
		t.Fatalf("HTTP request failed: %v", err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

func statuses(t *testing.T, address string, count int) []int {
	t.Helper()
	result := make([]int, 0, count)
	for index := 0; index < count; index++ {
		response := request(t, address)
		result = append(result, response.StatusCode)
		_ = response.Body.Close()
	}
	return result
}

func requireCounts(t *testing.T, values []int, allowed, blocked int) {
	t.Helper()
	var gotAllowed, gotBlocked int
	for _, status := range values {
		switch status {
		case http.StatusOK:
			gotAllowed++
		case http.StatusTooManyRequests:
			gotBlocked++
		default:
			t.Fatalf("unexpected HTTP status %d in %v", status, values)
		}
	}
	if gotAllowed != allowed || gotBlocked != blocked {
		t.Fatalf("allowed/blocked = %d/%d, want %d/%d; statuses=%v", gotAllowed, gotBlocked, allowed, blocked, values)
	}
}

func TestBuildsWithStandardLibrary(t *testing.T) {
	_ = build(t)
}

func TestRejectsInvalidLimits(t *testing.T) {
	binary := build(t)
	cases := [][]string{
		{"-addr", freeAddress(t)},
		{"-addr", freeAddress(t), "-limit", "0"},
		{"-addr", freeAddress(t), "-limit", "-1"},
		{"-addr", freeAddress(t), "-limit", "not-a-number"},
	}
	for _, arguments := range cases {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		command := exec.CommandContext(ctx, binary, arguments...)
		output, err := command.CombinedOutput()
		cancel()
		if ctx.Err() == context.DeadlineExceeded {
			t.Fatalf("invalid limit kept server running: %v", arguments)
		}
		if err == nil {
			t.Fatalf("invalid limit exited successfully: %v", arguments)
		}
		lower := strings.ToLower(string(output))
		if !strings.Contains(lower, "limit") && !strings.Contains(lower, "invalid") && !strings.Contains(lower, "error") {
			t.Fatalf("invalid limit needs a clear error, got %q", output)
		}
	}
}

func TestUsesSelectedAddress(t *testing.T) {
	server := startServer(t, 1)
	if response := request(t, server.address); response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
}

func TestAllowsUpToLimit(t *testing.T) {
	server := startServer(t, 3)
	values := statuses(t, server.address, 3)
	requireCounts(t, values, 3, 0)
}

func TestBlocksExcessWith429(t *testing.T) {
	server := startServer(t, 2)
	values := statuses(t, server.address, 3)
	if values[2] != http.StatusTooManyRequests {
		t.Fatalf("third request status = %d, want 429; statuses=%v", values[2], values)
	}
}

func TestVariableLimitCounts(t *testing.T) {
	low := startServer(t, 1)
	requireCounts(t, statuses(t, low.address, 2), 1, 1)
	high := startServer(t, 4)
	requireCounts(t, statuses(t, high.address, 5), 4, 1)
}

func TestRecoversAfterWindow(t *testing.T) {
	server := startServer(t, 1)
	requireCounts(t, statuses(t, server.address, 2), 1, 1)
	time.Sleep(1100 * time.Millisecond)
	if response := request(t, server.address); response.StatusCode != http.StatusOK {
		t.Fatalf("status after reset = %d, want 200", response.StatusCode)
	}
}

func TestConcurrentBurst(t *testing.T) {
	server := startServer(t, 5)
	const total = 40
	start := make(chan struct{})
	results := make(chan int, total)
	var wait sync.WaitGroup
	wait.Add(total)
	for index := 0; index < total; index++ {
		go func() {
			defer wait.Done()
			<-start
			client := &http.Client{Timeout: 2 * time.Second}
			response, err := client.Get("http://" + server.address + "/burst")
			if err != nil {
				results <- 0
				return
			}
			_ = response.Body.Close()
			results <- response.StatusCode
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	var values []int
	for status := range results {
		if status == 0 {
			t.Fatal("concurrent request failed")
		}
		values = append(values, status)
	}
	requireCounts(t, values, 5, total-5)
}

func TestRetryAfterHeader(t *testing.T) {
	server := startServer(t, 1)
	_ = request(t, server.address)
	blocked := request(t, server.address)
	if blocked.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", blocked.StatusCode)
	}
	if got := blocked.Header.Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want 1", got)
	}
}

func TestSurvivesRepeatedOverload(t *testing.T) {
	server := startServer(t, 2)
	requireCounts(t, statuses(t, server.address, 50), 2, 48)
	time.Sleep(1100 * time.Millisecond)
	if response := request(t, server.address); response.StatusCode != http.StatusOK {
		t.Fatalf("server did not recover after overload: status=%d stderr=%s", response.StatusCode, server.stderr.String())
	}
}

func Example_contract() {
	fmt.Println("HTTP 200 up to limit; HTTP 429 after limit")
	// Output: HTTP 200 up to limit; HTTP 429 after limit
}`

const baseConversionHarness = `package grader

import (
	"bytes"
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const submissionPath = "../submission/main.go"

type execution struct {
	stdout string
	stderr string
	exit   int
	err    error
}

func source(t *testing.T) string {
	t.Helper()
	value, err := os.ReadFile(submissionPath)
	if err != nil {
		t.Fatal(err)
	}
	return string(value)
}

func build(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "submission")
	command := exec.Command("go", "build", "-o", binary, submissionPath)
	command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, output)
	}
	return binary
}

func run(t *testing.T, input string) execution {
	t.Helper()
	binary := build(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, binary)
	command.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("submission timed out")
	}
	exitCode := 0
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			exitCode = exitError.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return execution{stdout: stdout.String(), stderr: stderr.String(), exit: exitCode, err: err}
}

func requireSuccessfulConversion(t *testing.T, result execution, base10, converted string) {
	t.Helper()
	if result.exit != 0 {
		t.Fatalf("exit = %d, stderr = %q", result.exit, result.stderr)
	}
	base10Pattern := regexp.MustCompile("Base 10:\\s*" + regexp.QuoteMeta(base10) + "(?:\\r?\\n|$)")
	convertedPattern := regexp.MustCompile("(?m)^Converted:\\s*" + regexp.QuoteMeta(converted) + "\\s*$")
	if !base10Pattern.MatchString(result.stdout) || !convertedPattern.MatchString(result.stdout) {
		t.Fatalf("unexpected stdout: %q", result.stdout)
	}
}

func requireGracefulError(t *testing.T, result execution, pattern string) {
	t.Helper()
	combined := result.stdout + "\n" + result.stderr
	if strings.Contains(strings.ToLower(combined), "panic:") {
		t.Fatalf("submission panicked: %s", combined)
	}
	if strings.Contains(result.stdout, "Converted:") {
		t.Fatalf("invalid input was converted: %q", result.stdout)
	}
	if !regexp.MustCompile("(?i)" + pattern).MatchString(combined) {
		t.Fatalf("no clear error matching %q in %q", pattern, combined)
	}
}

func TestStandardTranslationAndZero(t *testing.T) {
	requireSuccessfulConversion(t, run(t, "0\n10\n2\n"), "0", "0")
}

func TestAlphaNumericBaseConversion(t *testing.T) {
	requireSuccessfulConversion(t, run(t, "1A\n12\n20\n"), "22", "12")
}

func TestInvalidCharacterDropOut(t *testing.T) {
	requireGracefulError(t, run(t, "1Z\n10\n2\n"), "invalid|error|character|digit")
}

func TestBoundaryBaseEnforcement(t *testing.T) {
	t.Run("source below minimum", func(t *testing.T) {
		requireGracefulError(t, run(t, "10\n1\n2\n"), "invalid|error|must|between|range|outside")
	})
	t.Run("target above maximum", func(t *testing.T) {
		requireGracefulError(t, run(t, "10\n10\n21\n"), "invalid|error|must|between|range|outside")
	})
}

func TestIntraBaseCharacterValidation(t *testing.T) {
	requireGracefulError(t, run(t, "9\n8\n10\n"), "invalid|error|digit|exceed|illegal")
}

func TestBufferedInput(t *testing.T) {
	code := source(t)
	if strings.Contains(code, "fmt.Scanln(") || strings.Contains(code, "fmt.Scanf(") || strings.Contains(code, "fmt.Scan(") {
		t.Fatal("raw fmt.Scan input is not accepted")
	}
	buffered := strings.Contains(code, "bufio.NewReader(") || strings.Contains(code, "bufio.NewScanner(")
	if !buffered || !strings.Contains(code, "strings.TrimSpace(") {
		t.Fatal("expected bufio reader/scanner input with strings.TrimSpace")
	}
}

func TestManualConversion(t *testing.T) {
	code := source(t)
	if strings.Contains(code, "strconv.ParseInt") || strings.Contains(code, "strconv.FormatInt") {
		t.Fatal("built-in radix conversion shortcut found")
	}
}

func TestBuilderMemoryPattern(t *testing.T) {
	code := source(t)
	optimized := strings.Contains(code, "strings.Builder") || strings.Contains(code, "bytes.Buffer") || strings.Contains(code, "[]byte") || strings.Contains(code, "[]rune")
	if !optimized {
		t.Fatal("expected strings.Builder, bytes.Buffer, []byte, or []rune")
	}
	prepend := regexp.MustCompile("(?im)\\b(result|res|converted|output)\\s*=\\s*(string\\s*\\([^\\n]+\\)|[A-Za-z_][A-Za-z0-9_]*)\\s*\\+\\s*(result|res|converted|output)\\b")
	if prepend.MatchString(code) {
		t.Fatal("found repeated string prepending in a conversion loop")
	}
}

func TestOverflowInterception(t *testing.T) {
	code := source(t)
	guard := regexp.MustCompile("(?i)(MaxInt|\\^uint\\s*\\(|IntSize|overflow.{0,300}(>|/)|exceed.{0,300}(>|/))")
	if !guard.MatchString(code) {
		t.Fatal("no explicit platform-int overflow boundary check found")
	}
	result := run(t, "JJJJJJJJJJJJJJJJJJ\n20\n10\n")
	requireGracefulError(t, result, "overflow|exceed|too large|out of range")
}

func TestBuildsWithStandardLibrary(t *testing.T) {
	_ = build(t)
	file, err := parser.ParseFile(token.NewFileSet(), submissionPath, source(t), parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imported := range file.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		command := exec.Command("go", "list", "-f={{if .Standard}}standard{{end}}", path)
		command.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
		output, err := command.CombinedOutput()
		if err != nil || strings.TrimSpace(string(output)) != "standard" {
			t.Fatalf("import %q is not in the Go standard library", path)
		}
	}
}
`
