// main.go — titik masuk program.
//
// Cara pakai:
//
//	go run . path/to/input.cpp [path/to/grammar_cnf.txt]
//
// Program mencetak tepat satu baris ke stdout: "Accepted" atau "Syntax Error".
// Pesan kesalahan teknis (file tidak ditemukan, grammar tidak valid) dicetak ke
// stderr agar stdout tetap bersih.
//
// Untuk melihat hasil tiap tahap (berguna saat demo), jalankan dengan DEBUG=1:
//
//	DEBUG=1 go run . testcases/acc_1.cpp
//
// Output debug ditulis ke stderr, jadi tidak mengganggu output utama.
package main

import (
	"fmt"
	"os"
)

const defaultGrammarPath = "grammar_cnf.txt"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Penggunaan: go run . <input.cpp> [grammar_cnf.txt]")
		os.Exit(1)
	}

	inputPath := os.Args[1]
	grammarPath := defaultGrammarPath
	if len(os.Args) >= 3 {
		grammarPath = os.Args[2]
	}

	source, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca file input:", err)
		os.Exit(1)
	}

	grammar, err := LoadGrammar(grammarPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal memuat grammar:", err)
		os.Exit(1)
	}

	if Validate(string(source), grammar) {
		fmt.Println("Accepted")
	} else {
		fmt.Println("Syntax Error")
	}
}

// Validate menjalankan ketiga tahap sesuai flowchart:
// Split -> Multi-DFA -> CYK Parser.
func Validate(source string, grammar *Grammar) bool {
	debug := os.Getenv("DEBUG") == "1"

	// Tahap 1: Split
	lexemes := Split(source)
	if debug {
		fmt.Fprintf(os.Stderr, "[Split] %d lexeme: %q\n", len(lexemes), lexemes)
	}

	// Tahap 2: Multi-DFA
	tokens, rejected, ok := Tokenize(lexemes)
	if !ok {
		if debug {
			fmt.Fprintf(os.Stderr, "[Multi-DFA] lexeme %q ditolak semua DFA\n", rejected)
		}
		return false
	}
	if debug {
		fmt.Fprintf(os.Stderr, "[Multi-DFA] %d token: %v\n", len(tokens), TokenTypes(tokens))
	}

	// Tahap 3: CYK Parser
	accepted := CYK(tokens, grammar)
	if debug {
		fmt.Fprintf(os.Stderr, "[CYK] %s ada di sel puncak: %v\n", grammar.Start, accepted)
	}
	return accepted
}
