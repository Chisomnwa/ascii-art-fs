package ascii

import (
	"os"
	"strings"

) 

func BannerReader(file string) ([]string, error) {
	data, err := os.ReadFile(file) 

	if err != nil {
	return nil, err
	}

	lines := strings.Split(string(data), "\n")
	return lines, err
}

func BuildMap(lines []string) map[rune][]string {
	asciiMap := make(map[rune][]string)

	char := 32

	for i:= 1; 1 < len(lines); i += 9 {
		asciiMap[rune(char)] = lines[i : i+8]
		char++
	}
	return asciiMap
}

func PrintAscii(text string, asciiMap map[rune][]string) string {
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
	return result.String()
}