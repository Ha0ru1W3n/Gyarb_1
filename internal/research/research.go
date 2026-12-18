package research

import (
	"fmt"
	"go/scanner"
	"go/token"
	"strings"
)

type Requirement struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Value       string `json:"value,omitempty"`
}

const sharedInstructions = `You are producing one submission for a controlled Go code-generation research study.
Use Go 1.22. Return exactly one fenced code block labelled go and no prose outside it.
The code should be self-contained, idiomatic, deterministic for the stated input, and gofmt-formatted.
Satisfy these one-point grading requirements:
`

func BuildInstructions(requirements []Requirement) string {
	var builder strings.Builder
	builder.WriteString(sharedInstructions)
	for i, requirement := range requirements {
		_, _ = fmt.Fprintf(&builder, "%d. [%s] %s\n", i+1, requirement.ID, requirement.Description)
	}
	return builder.String()
}

func ExtractGoCode(output string) string {
	parts := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "```")
	if len(parts) < 3 {
		return strings.TrimSpace(output)
	}
	block := parts[1]
	if newline := strings.IndexByte(block, '\n'); newline >= 0 {
		block = block[newline+1:]
	}
	return strings.TrimSpace(block)
}

type JaccardSummary struct {
	Mean float64 `json:"mean"`
}

type SimilarityRecord struct {
	OutputText string
}

func Jaccard(records []SimilarityRecord) JaccardSummary {
	result := JaccardSummary{}
	sets := make([]map[string]struct{}, len(records))
	for i, record := range records {
		sets[i] = tokenSet(record.OutputText)
	}
	var total float64
	var pairs int
	for left := 0; left < len(records); left++ {
		for right := left + 1; right < len(records); right++ {
			intersection, union := setCounts(sets[left], sets[right])
			similarity := 1.0
			if union > 0 {
				similarity = float64(intersection) / float64(union)
			}
			total += similarity
			pairs++
		}
	}
	result.Mean = total / float64(pairs)
	return result
}

func tokenSet(output string) map[string]struct{} {
	result := make(map[string]struct{})
	for _, value := range goTokens(ExtractGoCode(output)) {
		result[value] = struct{}{}
	}
	return result
}

func goTokens(source string) []string {
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("submission.go", fileSet.Base(), len(source))
	var scan scanner.Scanner
	scan.Init(file, []byte(source), nil, 0)
	var result []string
	for {
		_, kind, literal := scan.Scan()
		if kind == token.EOF {
			break
		}
		value := literal
		if value == "" {
			value = kind.String()
		}
		result = append(result, value)
	}
	return result
}

func setCounts(left, right map[string]struct{}) (intersection, union int) {
	for value := range left {
		if _, ok := right[value]; ok {
			intersection++
		}
	}
	return intersection, len(left) + len(right) - intersection
}
