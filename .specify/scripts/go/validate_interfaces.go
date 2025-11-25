package main

import (
	"bufio"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: validate_interfaces <markdown-file>")
		os.Exit(1)
	}

	filePath := os.Args[1]
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	inGoBlock := false
	var goCode strings.Builder
	var blocks []string

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "```go") {
			inGoBlock = true
			continue
		}
		if strings.HasPrefix(line, "```") && inGoBlock {
			inGoBlock = false
			blocks = append(blocks, goCode.String())
			goCode.Reset()
			continue
		}
		if inGoBlock {
			goCode.WriteString(line + "\n")
		}
	}

	hasErrors := false
	for i, block := range blocks {
		// Wrap in package main to make it a valid file structure for parsing
		// Also add some common imports that might be used to avoid "undeclared name" errors during parsing if possible,
		// though parser.ParseFile mainly checks syntax, not type resolution.
		// However, if the code uses types that look like syntax errors (unlikely in Go), it might fail.
		// The main issue is that `parser.ParseFile` expects a full file.

		wrappedCode := "package main\n" +
			"import (\n\"context\"\n\"time\"\n\"fmt\"\n)\n" +
			block

		fset := token.NewFileSet()
		_, err := parser.ParseFile(fset, "", wrappedCode, parser.ParseComments)
		if err != nil {
			// Filter out "expected declaration" errors which might happen if the block is just statements (unlikely for interfaces)
			// But for interfaces, they are declarations.

			fmt.Printf("❌ Syntax error in block %d of %s:\n%v\n", i+1, filePath, err)
			hasErrors = true
		}
	}

	if hasErrors {
		os.Exit(1)
	}
}
