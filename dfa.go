package main

const dead = -1

type DFA struct {
	start  int
	accept map[int]bool
	delta  func(state int, c byte) int
}

func (d DFA) Run(s string) (int, bool) {
	state := d.start
	for i := 0; i < len(s); i++ {
		state = d.delta(state, s[i])
		if state == dead {
			return dead, false
		}
	}
	return state, d.accept[state]
}

func tableDelta(table map[int]map[byte]int) func(int, byte) int {
	return func(state int, c byte) int {
		row, ok := table[state]
		if !ok {
			return dead
		}
		next, ok := row[c]
		if !ok {
			return dead
		}
		return next
	}
}

const (
	clsLetter = iota
	clsDigit
	clsUnderscore
	clsOther
)

func charClass(c byte) int {
	switch {
	case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
		return clsLetter
	case c >= '0' && c <= '9':
		return clsDigit
	case c == '_':
		return clsUnderscore
	}
	return clsOther
}

func classDelta(table [][]int) func(int, byte) int {
	return func(state int, c byte) int {
		if state < 0 || state >= len(table) {
			return dead
		}
		return table[state][charClass(c)]
	}
}

var keywordDFA = DFA{
	start:  0,
	accept: map[int]bool{3: true, 4: true, 8: true, 13: true, 19: true},
	delta: tableDelta(map[int]map[byte]int{
		0:  {'i': 1, 'e': 5, 'w': 9, 'r': 14},
		1:  {'n': 2, 'f': 4},
		2:  {'t': 3},
		5:  {'l': 6},
		6:  {'s': 7},
		7:  {'e': 8},
		9:  {'h': 10},
		10: {'i': 11},
		11: {'l': 12},
		12: {'e': 13},
		14: {'e': 15},
		15: {'t': 16},
		16: {'u': 17},
		17: {'r': 18},
		18: {'n': 19},
	}),
}

var keywordFinal = map[int]Token{
	3:  KW_INT,
	4:  KW_IF,
	8:  KW_ELSE,
	13: KW_WHILE,
	19: KW_RETURN,
}

var identifierDFA = DFA{
	start:  0,
	accept: map[int]bool{1: true},
	delta: classDelta([][]int{
		{1, dead, 1, dead},
		{1, 1, 1, dead},
	}),
}

var integerDFA = DFA{
	start:  0,
	accept: map[int]bool{1: true},
	delta: classDelta([][]int{
		{dead, 1, dead, dead},
		{dead, 1, dead, dead},
	}),
}

var assignDFA = DFA{
	start:  0,
	accept: map[int]bool{1: true},
	delta: tableDelta(map[int]map[byte]int{
		0: {'=': 1},
	}),
}

var relOpDFA = DFA{
	start:  0,
	accept: map[int]bool{2: true, 4: true, 5: true, 6: true},
	delta: tableDelta(map[int]map[byte]int{
		0: {'=': 1, '!': 3, '<': 5, '>': 6},
		1: {'=': 2},
		3: {'=': 4},
		5: {'=': 4},
		6: {'=': 4},
	}),
}

var arithOpDFA = DFA{
	start:  0,
	accept: map[int]bool{1: true},
	delta: tableDelta(map[int]map[byte]int{
		0: {'+': 1, '-': 1, '*': 1, '/': 1},
	}),
}

var delimiterDFA = DFA{
	start:  0,
	accept: map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true},
	delta: tableDelta(map[int]map[byte]int{
		0: {'(': 1, ')': 2, '{': 3, '}': 4, ',': 5, ';': 6},
	}),
}

var delimiterFinal = map[int]Token{
	1: LPAREN,
	2: RPAREN,
	3: LBRACE,
	4: RBRACE,
	5: COMMA,
	6: SEMI,
}

func dfaKeyword(s string) (Token, bool) {
	state, ok := keywordDFA.Run(s)
	if !ok {
		return "", false
	}
	return keywordFinal[state], true
}

func dfaIdentifier(s string) (Token, bool) {
	_, ok := identifierDFA.Run(s)
	return ID, ok
}

func dfaInteger(s string) (Token, bool) {
	_, ok := integerDFA.Run(s)
	return INT_LIT, ok
}

func dfaAssignOp(s string) (Token, bool) {
	_, ok := assignDFA.Run(s)
	return ASSIGN, ok
}

func dfaRelOp(s string) (Token, bool) {
	_, ok := relOpDFA.Run(s)
	return REL_OP, ok
}

func dfaArithOp(s string) (Token, bool) {
	_, ok := arithOpDFA.Run(s)
	return ARITH_OP, ok
}

func dfaDelimiter(s string) (Token, bool) {
	state, ok := delimiterDFA.Run(s)
	if !ok {
		return "", false
	}
	return delimiterFinal[state], true
}

var dfaPipeline = []func(string) (Token, bool){
	dfaKeyword,
	dfaIdentifier,
	dfaInteger,
	dfaAssignOp,
	dfaRelOp,
	dfaArithOp,
	dfaDelimiter,
}

func MultiDFA(lexemes []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(lexemes))
	for _, lx := range lexemes {
		matched := false
		for _, dfa := range dfaPipeline {
			if tok, ok := dfa(lx); ok {
				tokens = append(tokens, tok)
				matched = true
				break
			}
		}
		if !matched {
			return nil, false
		}
	}
	return tokens, true
}
