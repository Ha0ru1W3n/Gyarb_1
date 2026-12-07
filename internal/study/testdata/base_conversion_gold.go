//our preset golden standard for the base converter program,
//all requirements to achieve this has been specified in the prompt.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const alphabet = "0123456789ABCDEFGHIJ"

var (
	errInvalidBase  = errors.New("base must be between 2 and 20")
	errInvalidDigit = errors.New("invalid digit")
	errOverflow     = errors.New("integer overflow")
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("number: ")
	number, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading number:", err)
		return
	}
	fmt.Print("base: ")
	sourceText, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading base:", err)
		return
	}
	fmt.Print("desired base: ")
	targetText, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading desired base:", err)
		return
	}

	number = strings.ToUpper(strings.TrimSpace(number))
	source, sourceErr := strconv.Atoi(strings.TrimSpace(sourceText))
	target, targetErr := strconv.Atoi(strings.TrimSpace(targetText))
	if sourceErr != nil || source < 2 || source > 20 || targetErr != nil || target < 2 || target > 20 {
		fmt.Fprintln(os.Stderr, errInvalidBase)
		return
	}
	value, err := toBase10(number, source)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Conversion error:", err)
		return
	}
	converted := fromBase10(value, target)
	fmt.Printf("Base 10: %d\n", value)
	fmt.Printf("Converted: %s\n", converted)
}

func toBase10(number string, base int) (int, error) {
	if number == "" {
		return 0, errInvalidDigit
	}
	maximum := int(^uint(0) >> 1)
	value := 0
	for _, character := range number {
		digit := strings.IndexRune(alphabet, character)
		if digit < 0 || digit >= base {
			return 0, errInvalidDigit
		}
		if value > (maximum-digit)/base {
			return 0, errOverflow
		}
		value = value*base + digit
	}
	return value, nil
}

func fromBase10(value, base int) string {
	if value == 0 {
		return "0"
	}
	var result strings.Builder
	for value > 0 {
		result.WriteByte(alphabet[value%base])
		value /= base
	}
	digits := []byte(result.String())
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}
