// splitter.go — Tahap 1: memecah source code menjadi daftar lexeme.
//
// Aturan pemotongan:
//   - Whitespace (' ', '\t', '\n', '\r') hanya menjadi pemisah lalu dibuang.
//   - Simbol tunggal ( ) { } , ; + - * / selalu dipotong berdiri sendiri,
//     walaupun menempel tanpa spasi (contoh: "10+2;" -> "10", "+", "2", ";").
//   - Karakter = ! < > dipotong sebagai operator. Jika diikuti '=', keduanya
//     digabung menjadi satu lexeme (==, !=, <=, >=).
//   - Karakter lain yang menempel (huruf, digit, '.', dll.) dikumpulkan utuh,
//     sehingga "2total" atau "3.14" tetap satu lexeme dan nanti ditolak DFA.
package main

func isWhitespace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isSingleSymbol(c rune) bool {
	switch c {
	case '(', ')', '{', '}', ',', ';', '+', '-', '*', '/':
		return true
	}
	return false
}

// isOperatorStart: karakter yang bisa menjadi awal operator = == != < <= > >=
func isOperatorStart(c rune) bool {
	return c == '=' || c == '!' || c == '<' || c == '>'
}

// Split memecah source code menjadi []string berisi lexeme.
func Split(source string) []string {
	var lexemes []string
	var current []rune // lexeme yang sedang dikumpulkan

	// flush memasukkan lexeme yang sedang dikumpulkan (jika ada) ke hasil.
	flush := func() {
		if len(current) > 0 {
			lexemes = append(lexemes, string(current))
			current = current[:0]
		}
	}

	chars := []rune(source)
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		switch {
		case isWhitespace(c):
			flush()

		case isSingleSymbol(c):
			flush()
			lexemes = append(lexemes, string(c))

		case isOperatorStart(c):
			flush()
			if i+1 < len(chars) && chars[i+1] == '=' {
				lexemes = append(lexemes, string(c)+"=") // ==, !=, <=, >=
				i++                                      // lewati '=' yang sudah dipakai
			} else {
				lexemes = append(lexemes, string(c)) // =, <, >, atau ! (nanti ditolak DFA)
			}

		default:
			current = append(current, c)
		}
	}
	flush()
	return lexemes
}
