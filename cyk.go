package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const StartSymbol = "PROGRAM"

type binaryRule struct {
	lhs, left, right int
}

type Grammar struct {
	index     map[string]int
	names     []string
	terminals map[string][]int
	binaries  []binaryRule
}

func (g *Grammar) id(name string) int {
	if i, ok := g.index[name]; ok {
		return i
	}
	g.index[name] = len(g.names)
	g.names = append(g.names, name)
	return g.index[name]
}

func LoadGrammar(path string) (*Grammar, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	g := &Grammar{index: map[string]int{}, terminals: map[string][]int{}}
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		parts := strings.SplitN(text, "->", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("baris %d tidak valid", line)
		}
		lhs := strings.TrimSpace(parts[0])
		for _, alt := range strings.Split(parts[1], "|") {
			rhs := strings.Fields(alt)
			switch len(rhs) {
			case 1:
				g.terminals[rhs[0]] = append(g.terminals[rhs[0]], g.id(lhs))
			case 2:
				g.binaries = append(g.binaries, binaryRule{g.id(lhs), g.id(rhs[0]), g.id(rhs[1])})
			default:
				return nil, fmt.Errorf("baris %d bukan CNF", line)
			}
		}
	}
	return g, sc.Err()
}

func (g *Grammar) CYK(tokens []Token) bool {
	n := len(tokens)
	if n == 0 {
		return false
	}
	start, ok := g.index[StartSymbol]
	if !ok {
		return false
	}
	v := len(g.names)

	table := make([][][]bool, n)
	for i := range table {
		table[i] = make([][]bool, n)
		for j := range table[i] {
			table[i][j] = make([]bool, v)
		}
	}

	for i, tok := range tokens {
		for _, a := range g.terminals[string(tok)] {
			table[i][i][a] = true
		}
	}

	for length := 2; length <= n; length++ {
		for i := 0; i+length-1 < n; i++ {
			j := i + length - 1
			cell := table[i][j]
			for k := i; k < j; k++ {
				left, right := table[i][k], table[k+1][j]
				for _, r := range g.binaries {
					if !cell[r.lhs] && left[r.left] && right[r.right] {
						cell[r.lhs] = true
					}
				}
			}
		}
	}

	return table[0][n-1][start]
}
