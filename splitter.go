package main

// isWhitespace mengecek apakah c adalah karakter pemisah.
func isWhitespace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// isSingleSymbol mengecek apakah c adalah simbol yang selalu berdiri sendiri.
func isSingleSymbol(c rune) bool {
	switch c {
	case '(', ')', ';', '=', '+', '-', '*', '/':
		return true
	}
	return false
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

	for _, c := range source {
		switch {
		case isWhitespace(c):
			flush()
		case isSingleSymbol(c):
			flush()
			lexemes = append(lexemes, string(c))
		default:
			current = append(current, c)
		}
	}
	flush() // lexeme terakhir
	return lexemes
}
