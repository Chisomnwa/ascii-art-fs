package ascii

import (
	"os"
	"strings"
)

func BannerReader(file string) ([]string, error) {
	/*
	Reads the banner files
	*/
	data, err := os.ReadFile(file) 

	if err != nil {
	return nil, err
	}

	lines := strings.Split(string(data), "\n")
	return lines, err
}

func BuildMap(lines []string) map[rune][]string {
	/*
	Build a map container for the banner files
	*/
	asciiMap := make(map[rune][]string)

	char := 32

	for i:= 1; i < len(lines); i += 9 {
		asciiMap[rune(char)] = lines[i : i+8]
		char++
	}
	return asciiMap
}

func PrintAscii(text string, asciiMap map[rune][]string) string {
	/*
	Prints the ascii characters
	*/
	var result strings.Builder
	
	words := strings.Split(text, "\\n")

	for i, line := range words {
		if line == "" {
			if i != 0 {
				result.WriteString("\n")
			}
			continue
		}

		// Loop through the characters in asciiMap
		// and print them horizontally row by row
		for row := 0; row < 8; row++ {
			for _, char := range line {
				result.WriteString(asciiMap[char][row])
			}
			result.WriteString("\n")
		}
	}

	// Retrieve and return the final accumulated string
	return result.String()
}