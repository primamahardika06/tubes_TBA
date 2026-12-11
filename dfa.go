package main

// Nama 7 token terminal.
const (
	VAR      = "VAR"
	INT_LIT  = "INT_LIT"
	FLOAT = "FLOAT"
	ASSIGN   = "ASSIGN"
	ARITH_OP = "ARITH_OP"
	LPAREN   = "LPAREN"
	RPAREN   = "RPAREN"
	SEMI     = "SEMI"
)

// ===================== Mesin DFA generik =====================

// DFA = (Q, Σ, δ, q0, F)
type DFA struct {
	Start  int                  // q0 : state awal
	Trans  map[int]map[rune]int // δ  : tabel transisi
	Accept map[int]string       // F  : state akhir -> token yang dihasilkan
}

func newDFA() *DFA {
	return &DFA{Start: 0, Trans: map[int]map[rune]int{}, Accept: map[int]string{}}
}

// addTrans menambahkan transisi from --c--> to untuk setiap karakter c di chars.
func (d *DFA) addTrans(from int, chars string, to int) {
	if d.Trans[from] == nil {
		d.Trans[from] = map[rune]int{}
	}
	for _, c := range chars {
		d.Trans[from][c] = to
	}
}

// Run menjalankan DFA pada lexeme.
// Mengembalikan (namaToken, true) jika diterima, atau ("", false) jika ditolak.
func (d *DFA) Run(lexeme string) (string, bool) {
	state := d.Start
	for _, c := range lexeme {
		next, ok := d.Trans[state][c]
		if !ok {
			return "", false // tidak ada transisi -> dead state -> rejected
		}
		state = next
	}
	tok, ok := d.Accept[state]
	return tok, ok
}

const (
	letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits  = "0123456789"
	float = "."
)

// ===================== Definisi 5 DFA =====================

// 1. dfaVariable: diawali huruf atau _, diikuti 0 atau lebih huruf, digit, atau _
//
//	q0 --[a-zA-Z_]--> q1 (accept)
//	q1 --[a-zA-Z0-9_]--> q1
var variableDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, letters+"_", 1)
	d.addTrans(1, letters+digits+"_", 1)
	d.Accept[1] = VAR
	return d
}()

// 2. dfaInteger: satu atau lebih digit
//
//	q0 --[0-9]--> q1 (accept)
//	q1 --[0-9]--> q1
var integerDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, digits, 1)
	d.addTrans(1, digits, 1)
	d.Accept[1] = INT_LIT
	return d
}()

var floatDFA = func() *DFA {
	d := newDFA()
	d.addTrans(digits, ".", digits)
	d.Accept[1] = FLOAT
	return d
}()

// 3. dfaAssignOp: tepat "="
//
//	q0 --'='--> q1 (accept)
var assignDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "=", 1)
	d.Accept[1] = ASSIGN
	return d
}()

// 4. dfaArithOp: tepat satu dari + - * /
//
//	q0 --[+-*/]--> q1 (accept)
var arithOpDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "+-*/", 1)
	d.Accept[1] = ARITH_OP
	return d
}()

// 5. dfaDelimiter: tepat satu dari ( ) ;
//
//	q0 --'('--> q1 (accept, LPAREN)
//	q0 --')'--> q2 (accept, RPAREN)
//	q0 --';'--> q3 (accept, SEMI)
var delimiterDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "(", 1)
	d.addTrans(0, ")", 2)
	d.addTrans(0, ";", 3)
	d.Accept[1] = LPAREN
	d.Accept[2] = RPAREN
	d.Accept[3] = SEMI
	return d
}()

// ===================== Fungsi-fungsi DFA =====================
// Masing-masing mengembalikan (namaToken, true) jika diterima,
// atau ("", false) jika rejected.

func dfaVariable(lexeme string) (string, bool)  { return variableDFA.Run(lexeme) }
func dfaInteger(lexeme string) (string, bool)   { return integerDFA.Run(lexeme) }
func dfaAssignOp(lexeme string) (string, bool)  { return assignDFA.Run(lexeme) }
func dfaArithOp(lexeme string) (string, bool)   { return arithOpDFA.Run(lexeme) }
func dfaDelimiter(lexeme string) (string, bool) { return delimiterDFA.Run(lexeme) }

// dfaModule memasangkan nama fungsi DFA dengan fungsinya (nama dipakai di output debug).
type dfaModule struct {
	Name string
	Fn   func(string) (string, bool)
}

// dfaPriority: urutan pengecekan sesuai tabel prioritas pada spesifikasi tugas.
var dfaPriority = []dfaModule{
	{"dfaVariable", dfaVariable},   // 1
	{"dfaInteger", dfaInteger},     // 2
	{"dfaAssignOp", dfaAssignOp},   // 3
	{"dfaArithOp", dfaArithOp},     // 4
	{"dfaDelimiter", dfaDelimiter}, // 5
}

// Token adalah hasil klasifikasi satu lexeme.
type Token struct {
	Type   string // nama token, misalnya "VAR"
	Lexeme string // teks aslinya, misalnya "total"
	DFA    string // nama fungsi DFA yang menerimanya
}

// Classify mencoba lexeme ke setiap DFA sesuai prioritas.
// DFA pertama yang menerima menentukan jenis tokennya.
func Classify(lexeme string) (Token, bool) {
	for _, m := range dfaPriority {
		if tokType, ok := m.Fn(lexeme); ok {
			return Token{Type: tokType, Lexeme: lexeme, DFA: m.Name}, true
		}
	}
	return Token{Lexeme: lexeme}, false // rejected oleh semua DFA
}

// MultiDFA mengubah []lexeme menjadi []Token.
// Jika ada satu lexeme yang rejected oleh semua DFA, proses berhenti:
// mengembalikan lexeme yang gagal dan ok = false.
func MultiDFA(lexemes []string) (tokens []Token, rejected string, ok bool) {
	tokens = make([]Token, 0, len(lexemes))
	for _, lx := range lexemes {
		tok, accepted := Classify(lx)
		if !accepted {
			return nil, lx, false
		}
		tokens = append(tokens, tok)
	}
	return tokens, "", true
}
