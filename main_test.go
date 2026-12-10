package main

import (
	"reflect"
	"testing"
)

const sample = `int main() {
    int x = 10+2;
    if (x >= 12) {
        return x;
    }
}`

func TestSplit(t *testing.T) {
	want := []string{"int", "main", "(", ")", "{", "int", "x", "=", "10", "+", "2", ";",
		"if", "(", "x", ">=", "12", ")", "{", "return", "x", ";", "}", "}"}
	if got := Split(sample); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if got := Split("a<=b!=c==d>e<f!g 2total 3.14"); !reflect.DeepEqual(got,
		[]string{"a", "<=", "b", "!=", "c", "==", "d", ">", "e", "<", "f", "!", "g", "2total", "3.14"}) {
		t.Fatalf("got %v", got)
	}
}

func TestMultiDFA(t *testing.T) {
	want := []Token{KW_INT, ID, LPAREN, RPAREN, LBRACE, KW_INT, ID, ASSIGN, INT_LIT,
		ARITH_OP, INT_LIT, SEMI, KW_IF, LPAREN, ID, REL_OP, INT_LIT, RPAREN,
		LBRACE, KW_RETURN, ID, SEMI, RBRACE, RBRACE}
	got, ok := MultiDFA(Split(sample))
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	if _, ok := MultiDFA([]string{"int", "2total", "=", "10", ";"}); ok {
		t.Fatal("2total harus ditolak")
	}
	cases := map[string]Token{
		"int": KW_INT, "if": KW_IF, "else": KW_ELSE, "while": KW_WHILE, "return": KW_RETURN,
		"in": ID, "integer": ID, "If": ID, "_x1": ID, "returns": ID, "0": INT_LIT, "007": INT_LIT,
		"=": ASSIGN, "==": REL_OP, "!=": REL_OP, "<": REL_OP, ">": REL_OP, "<=": REL_OP, ">=": REL_OP,
		"+": ARITH_OP, "-": ARITH_OP, "*": ARITH_OP, "/": ARITH_OP,
		"(": LPAREN, ")": RPAREN, "{": LBRACE, "}": RBRACE, ",": COMMA, ";": SEMI,
	}
	for lx, want := range cases {
		got, ok := MultiDFA([]string{lx})
		if !ok || got[0] != want {
			t.Errorf("%q: got %v", lx, got)
		}
	}
	for _, lx := range []string{"!", "3.14", "a.b", "#", "=<"} {
		if _, ok := MultiDFA([]string{lx}); ok {
			t.Errorf("%q harus ditolak", lx)
		}
	}
}

func TestCYK(t *testing.T) {
	g, err := LoadGrammar("grammar_cnf.txt")
	if err != nil {
		t.Fatal(err)
	}
	valid, _ := MultiDFA(Split(sample))
	if !g.CYK(valid) {
		t.Fatal("contoh 1 harus Accepted")
	}
	invalid := append(append([]Token{}, valid[:11]...), valid[12:]...)
	if g.CYK(invalid) {
		t.Fatal("contoh 2 harus Syntax Error")
	}
}
