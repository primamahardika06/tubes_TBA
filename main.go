package main

import (
	"fmt"
	"os"
	"strings"
)

// File .cpp tidak boleh diletakkan sejajar dengan file .go (Go akan menolak
// mem-build package), jadi example.cpp disimpan di folder testcases/.
const defaultInput = "testcases/example.cpp"

func main() {
	inputPath := defaultInput
	if len(os.Args) >= 2 {
		inputPath = os.Args[1]
	}

	source, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca file input:", err)
		os.Exit(1)
	}

	fmt.Println(Run(string(source)))
}

// Run menjalankan kedua tahap sesuai flowchart (Split -> Multi-DFA)
// dan mengembalikan teks output program.
func Run(source string) string {
	debug := os.Getenv("DEBUG") == "1"

	// Tahap 1: Split
	lexemes := Split(source)
	if debug {
		fmt.Fprintf(os.Stderr, "[Split] %d string: %q\n", len(lexemes), lexemes)
	}

	// Tahap 2: Multi-DFA
	tokens, rejected, ok := MultiDFA(lexemes)
	if !ok {
		if debug {
			for _, m := range dfaPriority {
				fmt.Fprintf(os.Stderr, "[Multi-DFA] %-10q -> %-12s -> rejected\n", rejected, m.Name)
			}
		}
		return "Syntax Error"
	}
	if debug {
		for _, t := range tokens {
			fmt.Fprintf(os.Stderr, "[Multi-DFA] %-10q -> %-12s -> %s\n", t.Lexeme, t.DFA, t.Type)
		}
	}

	return FormatTokens(tokens)
}

// FormatTokens mengubah []Token menjadi teks "[VAR, ASSIGN, ...]".
func FormatTokens(tokens []Token) string {
	types := make([]string, len(tokens))
	for i, t := range tokens {
		types[i] = t.Type
	}
	return "[" + strings.Join(types, ", ") + "]"
}
