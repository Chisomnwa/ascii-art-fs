# ASCII ART FS

A command-line tool written in Go that converts strings into ASCII art banners using different font templates.

# Objectives

This program takes a string input and a banner template name, then outputs the string rendered in ASCII art using the specified banner style.



## Features

- Generate ASCII art for text input
- Support for multi-line text using `\\n` separator
- Handles special characters and spaces
- Font-based rendering (8 lines per character)

## Available Banners
|  Banner  |  Description
|  -------- | -----------
| standard | Classic ASCII block letters |
| shadow | Letters with a shadow effect |
| thinkertoy | Lighter, rounded ASCII style |


## Installation

Prerequisites: Go 1.18 or higher

Clone the repository and navigate to the project directory:

```bash

git clone https://acad.learn2earn.ng/git/aadeboga/ascii-art-fs.git

cd ascii-art-fs

```

## Usage

```bash

Usage: `go run . [STRING] [BANNER]`

Examples: `go run . "hello" standard`
```


Build and run the program:

```bash

go build -o ascii-art-fs

./ascii-art-fs "Hello world" standard

```

Or run directly:

```bash

go run . "Hello World"

```

### Examples

- Single line: `go run . "Hello" standard`
- Multi-line `go run . "Hello\\nWorld" thinkertoy`
- With special characters: `go run . "{Hello Human $%&}" shadow`

### Outuput

The program outputs ASCII art to the console. For example, input `"hello\\n\\nthere standard"` produces:

```
 _              _   _
| |            | | | |
| |__     ___  | | | |   ___
|  _ \   / _ \ | | | |  / _ \
| | | | |  __/ | | | | | (_) |
|_| |_|  \___| |_| |_|  \___/


 _     _
| |   | |
| |_  | |__     ___   _ __    ___
| __| |  _ \   / _ \ | '__|  / _ \
\ |_  | | | | |  __/ | |    |  __/
 \__| |_| |_|  \___| |_|     \___|
```


## Project Structure
ascii-art-fs/  
├── main.go  
├── main_test.go  
├── ascii/  
│   ├── ascii-fs.go  
│   └── ascii-fs_test.go  
├── banners/  
│   ├── standard.txt  
│   ├── shadow.txt  
│   └── thinkertoy.txt  
└── README.md  

## License

This project is for educational purposes.