package main

import (
	"fmt"
	"os"
)

const (
	msgAccepted    = "Accepted"
	msgSyntaxError = "Syntax Error"
)

func Analyze(source string, grammar *Grammar) bool {
	lexemes := Split(source)
	tokens, ok := MultiDFA(lexemes)
	if !ok {
		return false
	}
	return grammar.CYK(tokens)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . path/to/input.cpp [grammar_cnf.txt]")
		os.Exit(2)
	}

	grammarPath := "grammar_cnf.txt"
	if len(os.Args) >= 3 {
		grammarPath = os.Args[2]
	}

	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	grammar, err := LoadGrammar(grammarPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if Analyze(string(src), grammar) {
		fmt.Println(msgAccepted)
	} else {
		fmt.Println(msgSyntaxError)
	}
}
