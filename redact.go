package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Entry struct {
	LowMatch      string
	OriginalMatch string
	Replace       string
}

func main() {
	configFile := flag.String("config", "", "Path to the config file")
	sourceFile := flag.String("source", "", "Path to the source text file")
	outputFile := flag.String("output", "", "Path to the output text file")
	fuzzyThresh := flag.Int("fuzzy", 0, "Fuzzy matching threshold (max Levenshtein distance, 0 to disable)")
	flag.Parse()

	if *configFile == "" || *sourceFile == "" || *outputFile == "" {
		fmt.Println("Usage: go run main.go -config=config.txt -source=input.txt -output=output.txt -fuzzy=2")
		os.Exit(1)
	}

	// Read config file
	configData, err := os.ReadFile(*configFile)
	if err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
		os.Exit(1)
	}
	configLines := strings.Split(string(configData), "\n")
	entries := make(map[string]Entry) // key: low_match
	for _, line := range configLines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		match := fields[0]
		replace := strings.Join(fields[1:], " ")
		lowMatch := strings.ToLower(match)
		entries[lowMatch] = Entry{
			LowMatch:      lowMatch,
			OriginalMatch: match,
			Replace:       replace,
		}
	}

	// Read source text
	textData, err := os.ReadFile(*sourceFile)
	if err != nil {
		fmt.Printf("Error reading source file: %v\n", err)
		os.Exit(1)
	}
	originalText := string(textData)
	text := originalText

	// Perform exact replacements and count stats
	stats := make(map[string]int)
	for _, entry := range entries {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(entry.OriginalMatch) + `\b`)
		count := 0
		text = re.ReplaceAllStringFunc(text, func(found string) string {
			count++
			return entry.Replace
		})
		if count > 0 {
			stats[entry.OriginalMatch] = count
		}
	}

	// Write output file
	err = os.WriteFile(*outputFile, []byte(text), 0644)
	if err != nil {
		fmt.Printf("Error writing output file: %v\n", err)
		os.Exit(1)
	}

	// Print substitution stats
	fmt.Println("Substitution stats:")
	for match, count := range stats {
		fmt.Printf("Substituted '%s' %d times\n", match, count)
	}
	if len(stats) == 0 {
		fmt.Println("No substitutions made.")
	}

	// Fuzzy matching warnings (if threshold > 0)
	if *fuzzyThresh > 0 {
		// Extract unique words from original text
		wordRe := regexp.MustCompile(`\b\w+\b`)
		words := wordRe.FindAllString(originalText, -1)
		uniqueWords := make(map[string]string) // low -> one original casing
		for _, w := range words {
			low := strings.ToLower(w)
			if _, ok := uniqueWords[low]; !ok {
				uniqueWords[low] = w
			}
		}

		// Check for fuzzy matches
		warnings := false
		for lowWord, origWord := range uniqueWords {
			for _, entry := range entries {
				dist := levenshtein(lowWord, entry.LowMatch)
				if dist > 0 && dist <= *fuzzyThresh {
					fmt.Printf("Warning: word '%s' fuzzy matches '%s' (Levenshtein distance %d)\n", origWord, entry.OriginalMatch, dist)
					warnings = true
				}
			}
		}
		if !warnings {
			fmt.Println("No fuzzy match warnings.")
		}
	}
}

// Levenshtein distance function
func levenshtein(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	if a == b {
		return 0
	}

	matrix := make([][]int, len(a)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(b)+1)
	}

	for i := 0; i <= len(a); i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len(b); j++ {
		matrix[0][j] = j
	}

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			matrix[i][j] = min(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,      // insertion
				matrix[i-1][j-1]+cost, // substitution
			)
		}
	}

	return matrix[len(a)][len(b)]
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
