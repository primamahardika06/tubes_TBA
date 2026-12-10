// grammar.go — membaca dan memvalidasi grammar CNF dari file grammar_cnf.txt.
//
// Format file:
//   - Satu aturan per baris: "LHS -> A B" (aturan biner) atau "LHS -> TERMINAL".
//   - Baris kosong dan baris yang diawali '#' diabaikan.
//   - TERMINAL wajib salah satu dari 16 nama token di dfa.go.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// StartSymbol: simbol awal grammar (lihat flowchart: "PROGRAM ada di akhir").
const StartSymbol = "PROGRAM"

// BinaryRule merepresentasikan aturan A -> B C.
type BinaryRule struct {
	LHS, Left, Right string
}

// Grammar dalam bentuk CNF.
type Grammar struct {
	Start         string
	TerminalRules map[string][]string // terminal -> daftar LHS (A -> terminal)
	BinaryRules   []BinaryRule        // daftar aturan A -> B C
}

// LoadGrammar membaca file grammar CNF dan memastikan setiap aturan benar-benar CNF.
func LoadGrammar(path string) (*Grammar, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	isTerminal := map[string]bool{}
	for _, t := range AllTokenTypes {
		isTerminal[t] = true
	}

	g := &Grammar{Start: StartSymbol, TerminalRules: map[string][]string{}}
	hasStart := false

	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "->", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("baris %d: tidak ada '->': %q", lineNo, line)
		}
		lhs := strings.TrimSpace(parts[0])
		rhs := strings.Fields(parts[1])

		if lhs == "" || strings.Contains(lhs, " ") || isTerminal[lhs] {
			return nil, fmt.Errorf("baris %d: ruas kiri harus satu variabel: %q", lineNo, line)
		}
		if lhs == g.Start {
			hasStart = true
		}

		switch len(rhs) {
		case 1: // A -> terminal
			if !isTerminal[rhs[0]] {
				return nil, fmt.Errorf("baris %d: %q bukan nama token (atau unit production, tidak boleh di CNF)", lineNo, rhs[0])
			}
			g.TerminalRules[rhs[0]] = append(g.TerminalRules[rhs[0]], lhs)
		case 2: // A -> B C
			if isTerminal[rhs[0]] || isTerminal[rhs[1]] {
				return nil, fmt.Errorf("baris %d: aturan biner tidak boleh berisi terminal: %q", lineNo, line)
			}
			g.BinaryRules = append(g.BinaryRules, BinaryRule{LHS: lhs, Left: rhs[0], Right: rhs[1]})
		default:
			return nil, fmt.Errorf("baris %d: ruas kanan harus 1 terminal atau 2 variabel: %q", lineNo, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !hasStart {
		return nil, fmt.Errorf("simbol awal %s tidak ditemukan di grammar", g.Start)
	}
	return g, nil
}
