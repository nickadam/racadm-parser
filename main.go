package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	var data map[string]interface{}
	var err error

	// Read from stdin if no arguments, otherwise from file
	if len(os.Args) < 2 {
		data, err = parseRacadm(os.Stdin)
	} else {
		data, err = parseRacadmFile(os.Args[1])
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Output as compressed JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(jsonData))
}

func parseRacadmFile(filename string) (map[string]interface{}, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return parseRacadm(file)
}

func parseRacadm(reader *os.File) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	var currentSection string
	var sectionData map[string]interface{}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and security alerts
		if trimmed == "" || strings.HasPrefix(trimmed, "Security Alert:") ||
			strings.HasPrefix(trimmed, "Continuing execution") {
			continue
		}

		// Check if this is a section header (ends with colon, no '=')
		if strings.HasSuffix(trimmed, ":") && !strings.Contains(trimmed, "=") {
			// Save previous section if it exists
			if currentSection != "" && sectionData != nil {
				result[currentSection] = sectionData
			}

			// Start new section
			currentSection = strings.TrimSuffix(trimmed, ":")
			sectionData = make(map[string]interface{})
			continue
		}

		// Parse key-value pairs
		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := normalizeWhitespace(strings.TrimSpace(parts[0]))
				value := strings.TrimSpace(parts[1])

				// Add to current section or root
				if currentSection != "" && sectionData != nil {
					sectionData[key] = value
				} else {
					result[key] = value
				}
			}
		}
	}

	// Save last section
	if currentSection != "" && sectionData != nil {
		result[currentSection] = sectionData
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func normalizeWhitespace(s string) string {
	// Replace multiple spaces/tabs with a single space
	var result strings.Builder
	lastWasSpace := false

	for _, r := range s {
		if r == ' ' || r == '\t' {
			if !lastWasSpace {
				result.WriteRune(' ')
				lastWasSpace = true
			}
		} else {
			result.WriteRune(r)
			lastWasSpace = false
		}
	}

	return result.String()
}
