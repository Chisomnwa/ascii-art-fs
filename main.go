package main

import (
	"ascii-fs/ascii"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	// General argument check
	argument := os.Args
	if len(argument) < 2 || len(argument) > 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]\n\nEX: go run . something standard")
		return
	}

	var text string
	var banner string = "standard.txt"
	var outputfile string

	// Case 1 : go run . "Hello"
	if len(argument) == 2 {
		text = argument[1]
	}

	if len(argument) == 3 {
		// Case 2 : go run . --output=<outputfile> "Hello"
		if strings.HasPrefix(argument[1], "--output=") {  // check for output flag

			outputSlice := strings.Split(argument[1], "=")  // seperate flag from file name

			if len(outputSlice) == 2 && outputSlice[1] != "" {  // check if file name is not empty

				outputfile = outputSlice[1] // assign output file to index 2
			} else {
				// return usage if file name is empty
				fmt.Println("Usage: go run . --output<filename> [STRING]")
				return
			}

			text = argument[2] 
		
		} else {
			// Case 3 : go run . "Hello" shadow
			text = argument[1]
			banner = argument[2] + ".txt"
		}
	}

	// Read the file
	read, err := ascii.BannerReader("banners/" + banner)
	if err != nil {
		log.Fatal(err)
	}

	// Build the asciimap
	asciiMap := ascii.BuildMap(read)

	// Print the ascii art from text
	result := ascii.PrintAscii(text, asciiMap)

	// Check the outputfile
	if outputfile != "" {
		err := os.WriteFile(outputfile, []byte(result), 0644)
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	// Otherwise print the result
	fmt.Print(result)

}
