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

// BuildInstructions forwards exactly the instructions needed,
// overlapping somewhat with prompt, but we keep it separate
const sharedInstructions = `You are producing one submission for a controlled Go code-generation research study.
Use Go 1.22. Return exactly one fenced code block labelled go and no prose outside it.
The code should be self-contained, idiomatic, deterministic for the stated input, and gofmt-formatted.
Satisfy these one-point grading requirements:
`

func BuildInstructions(requirements []Requirement) string {
	var builder strings.Builder
	//appends the model instructions to builder
	builder.WriteString(sharedInstructions)
	//turns the requirement list into readable information for the model
	for i, requirement := range requirements {
		_, _ = fmt.Fprintf(&builder, "%d. [%s] %s\n", i+1, requirement.ID, requirement.Description)
	}
	//return formatted instructions
	return builder.String()
}

func ExtractGoCode(output string) string {
	// Normalize Windows line endings so the code can recognize it
	parts := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "```")
	// Splitting on triple backticks to find content inside each block.
	if len(parts) < 3 {
		return strings.TrimSpace(output)
	}
	block := parts[1]
	// Treat the first line as the optional language label (for example, "go").
	if newline := strings.IndexByte(block, '\n'); newline >= 0 {
		block = block[newline+1:]
	}
	return strings.TrimSpace(block)
}

// JaccardSummary holds result of comparing the records,
// average similarity score across all pairs
type JaccardSummary struct {
	Mean float64 `json:"mean"`
}

// SimilarityRecord holds a single record for similarity comparison
type SimilarityRecord struct {
	OutputText string
}

func Jaccard(records []SimilarityRecord) JaccardSummary {
	result := JaccardSummary{}
	//a slice with one slot for each record
	sets := make([]map[string]struct{}, len(records))
	//loop takes each records output and makes a set of tokens saved in sets
	for i, record := range records {
		sets[i] = tokenSet(record.OutputText)
	}
	var total float64
	var pairs int
	//the Jaccard algorithm
	for left := 0; left < len(records); left++ {
		for right := left + 1; right < len(records); right++ {
			intersection, union := setCounts(sets[left], sets[right])
			similarity := 1.0
			if union > 0 {
				similarity = float64(intersection) / float64(union)
			}
			//add the similarity to the total and increment the pair count
			total += similarity
			pairs++
		}
	}
	//calculate average Jaccard value
	result.Mean = total / float64(pairs)
	return result
}

// for this we don't use words to do Jaccard, we use tokens,
// small Go code pieces, one record is a few hundred tokens
func tokenSet(output string) map[string]struct{} {
	result := make(map[string]struct{})
	for _, value := range goTokens(ExtractGoCode(output)) {
		//pull the Go code from the response and split into golang tokens
		//and added to the map
		result[value] = struct{}{}
	}
	return result
}

// goTokens takes Go source code and returns a slice of its tokens as strings
func goTokens(source string) []string {
	fileSet := token.NewFileSet()
	//creates a go scanner and gives it the source code
	//this gives the scanner a file description
	file := fileSet.AddFile("submission.go", fileSet.Base(), len(source))
	var scan scanner.Scanner
	//tells scanner to read source code
	scan.Init(file, []byte(source), nil, 0)
	//result creates an empty list that will be filled with tokens
	var result []string
	for {
		//returns tokens position, type and text
		_, kind, literal := scan.Scan()
		//break if end of the code
		if kind == token.EOF {
			break
		}
		//use the literal value if available, otherwise use the token kind
		value := literal
		if value == "" {
			value = kind.String()
		}
		//append the value to result
		result = append(result, value)
	}
	return result
}

// setCounts calculates the intersection and union of two sets
func setCounts(left, right map[string]struct{}) (intersection, union int) {
	for value := range left {
		if _, ok := right[value]; ok {
			intersection++
		}
	}
	//calculate union count
	return intersection, len(left) + len(right) - intersection
}
