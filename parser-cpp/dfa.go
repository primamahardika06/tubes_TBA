// dfa.go — Tahap 2: Multi-DFA untuk mengklasifikasikan lexeme menjadi token.
//
// Setiap DFA dibuat manual dengan STATE TRANSITION TABLE (tanpa package regexp).
// Tabel transisi disimpan sebagai map[state]map[karakter]stateBerikutnya.
// Jika suatu karakter tidak punya transisi dari state saat ini, DFA masuk ke
// "dead state" dan lexeme langsung ditolak (Reject).
//
// Rancangan lengkap setiap DFA (diagram + tabel) ada di docs/rancangan_dfa.md.
package main

// Nama 16 token terminal (harus sama persis dengan yang dipakai grammar_cnf.txt).
const (
	KW_INT    = "KW_INT"
	KW_IF     = "KW_IF"
	KW_ELSE   = "KW_ELSE"
	KW_WHILE  = "KW_WHILE"
	KW_RETURN = "KW_RETURN"
	ID        = "ID"
	INT_LIT   = "INT_LIT"
	ASSIGN    = "ASSIGN"
	REL_OP    = "REL_OP"
	ARITH_OP  = "ARITH_OP"
	LPAREN    = "LPAREN"
	RPAREN    = "RPAREN"
	LBRACE    = "LBRACE"
	RBRACE    = "RBRACE"
	COMMA     = "COMMA"
	SEMI      = "SEMI"
)

// AllTokenTypes dipakai grammar.go untuk memeriksa nama terminal.
var AllTokenTypes = []string{
	KW_INT, KW_IF, KW_ELSE, KW_WHILE, KW_RETURN,
	ID, INT_LIT, ASSIGN, REL_OP, ARITH_OP,
	LPAREN, RPAREN, LBRACE, RBRACE, COMMA, SEMI,
}

// Token adalah hasil klasifikasi satu lexeme.
type Token struct {
	Type   string // salah satu dari 16 nama token
	Lexeme string // teks aslinya, misalnya "total"
}

// ===================== Mesin DFA generik =====================

// DFA = (Q, Σ, δ, q0, F)
type DFA struct {
	Start  int                  // q0
	Trans  map[int]map[rune]int // δ : tabel transisi
	Accept map[int]string       // F : state akhir -> token yang dihasilkan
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
// Mengembalikan (namaToken, true) jika Accept, atau ("", false) jika Reject.
func (d *DFA) Run(lexeme string) (string, bool) {
	state := d.Start
	for _, c := range lexeme {
		next, ok := d.Trans[state][c]
		if !ok {
			return "", false // tidak ada transisi -> dead state -> Reject
		}
		state = next
	}
	tok, ok := d.Accept[state]
	return tok, ok
}

const (
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	letters   = lowercase + uppercase
	digits    = "0123456789"
)

// ===================== Definisi 7 DFA =====================

// 1. dfaKeyword: menerima tepat "int", "if", "else", "while", "return".
var keywordDFA = func() *DFA {
	d := newDFA()
	// int / if
	d.addTrans(0, "i", 1)
	d.addTrans(1, "n", 2)
	d.addTrans(2, "t", 3) // q3 = "int"
	d.addTrans(1, "f", 4) // q4 = "if"
	// else
	d.addTrans(0, "e", 5)
	d.addTrans(5, "l", 6)
	d.addTrans(6, "s", 7)
	d.addTrans(7, "e", 8) // q8 = "else"
	// while
	d.addTrans(0, "w", 9)
	d.addTrans(9, "h", 10)
	d.addTrans(10, "i", 11)
	d.addTrans(11, "l", 12)
	d.addTrans(12, "e", 13) // q13 = "while"
	// return
	d.addTrans(0, "r", 14)
	d.addTrans(14, "e", 15)
	d.addTrans(15, "t", 16)
	d.addTrans(16, "u", 17)
	d.addTrans(17, "r", 18)
	d.addTrans(18, "n", 19) // q19 = "return"

	d.Accept[3] = KW_INT
	d.Accept[4] = KW_IF
	d.Accept[8] = KW_ELSE
	d.Accept[13] = KW_WHILE
	d.Accept[19] = KW_RETURN
	return d
}()

// 2. dfaIdentifier: [a-zA-Z_][a-zA-Z0-9_]*
var identifierDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, letters+"_", 1)
	d.addTrans(1, letters+digits+"_", 1)
	d.Accept[1] = ID
	return d
}()

// 3. dfaInteger: [0-9]+
var integerDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, digits, 1)
	d.addTrans(1, digits, 1)
	d.Accept[1] = INT_LIT
	return d
}()

// 4. dfaAssignOp: tepat "="
var assignDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "=", 1)
	d.Accept[1] = ASSIGN
	return d
}()

// 5. dfaRelOp: "==", "!=", "<", ">", "<=", ">=" ("!" atau "=" tunggal ditolak)
var relOpDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "=", 1) // q1 bukan state akhir ("=" saja milik ASSIGN)
	d.addTrans(1, "=", 2) // "=="
	d.addTrans(0, "!", 3) // q3 bukan state akhir ("!" tunggal wajib Reject)
	d.addTrans(3, "=", 4) // "!="
	d.addTrans(0, "<", 5) // "<"
	d.addTrans(5, "=", 6) // "<="
	d.addTrans(0, ">", 7) // ">"
	d.addTrans(7, "=", 8) // ">="
	for _, s := range []int{2, 4, 5, 6, 7, 8} {
		d.Accept[s] = REL_OP
	}
	return d
}()

// 6. dfaArithOp: tepat satu dari + - * /
var arithOpDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "+-*/", 1)
	d.Accept[1] = ARITH_OP
	return d
}()

// 7. dfaDelimiter: tepat satu dari ( ) { } , ;
var delimiterDFA = func() *DFA {
	d := newDFA()
	d.addTrans(0, "(", 1)
	d.addTrans(0, ")", 2)
	d.addTrans(0, "{", 3)
	d.addTrans(0, "}", 4)
	d.addTrans(0, ",", 5)
	d.addTrans(0, ";", 6)
	d.Accept[1] = LPAREN
	d.Accept[2] = RPAREN
	d.Accept[3] = LBRACE
	d.Accept[4] = RBRACE
	d.Accept[5] = COMMA
	d.Accept[6] = SEMI
	return d
}()

// ===================== Fungsi-fungsi DFA =====================
// Masing-masing mengembalikan (namaToken, true) untuk Accept atau ("", false) untuk Reject.

func dfaKeyword(lexeme string) (string, bool)    { return keywordDFA.Run(lexeme) }
func dfaIdentifier(lexeme string) (string, bool) { return identifierDFA.Run(lexeme) }
func dfaInteger(lexeme string) (string, bool)    { return integerDFA.Run(lexeme) }
func dfaAssignOp(lexeme string) (string, bool)   { return assignDFA.Run(lexeme) }
func dfaRelOp(lexeme string) (string, bool)      { return relOpDFA.Run(lexeme) }
func dfaArithOp(lexeme string) (string, bool)    { return arithOpDFA.Run(lexeme) }
func dfaDelimiter(lexeme string) (string, bool)  { return delimiterDFA.Run(lexeme) }

// dfaPriority: urutan pengecekan sesuai Tabel 4.1.
// Keyword wajib dicek sebelum Identifier, karena "int" juga cocok pola identifier.
var dfaPriority = []func(string) (string, bool){
	dfaKeyword,    // 1
	dfaIdentifier, // 2
	dfaInteger,    // 3
	dfaAssignOp,   // 4
	dfaRelOp,      // 5
	dfaArithOp,    // 6
	dfaDelimiter,  // 7
}

// Classify mencoba lexeme ke setiap DFA sesuai prioritas.
// DFA pertama yang Accept menentukan jenis tokennya.
func Classify(lexeme string) (Token, bool) {
	for _, dfa := range dfaPriority {
		if tokType, ok := dfa(lexeme); ok {
			return Token{Type: tokType, Lexeme: lexeme}, true
		}
	}
	return Token{}, false // ditolak oleh semua DFA
}

// Tokenize mengubah []lexeme menjadi []Token.
// Jika ada satu lexeme yang ditolak semua DFA, proses berhenti:
// mengembalikan lexeme yang gagal dan ok = false.
func Tokenize(lexemes []string) (tokens []Token, rejected string, ok bool) {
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

// TokenTypes mengambil nama token saja (untuk output debug).
func TokenTypes(tokens []Token) []string {
	types := make([]string, len(tokens))
	for i, t := range tokens {
		types[i] = t.Type
	}
	return types
}
