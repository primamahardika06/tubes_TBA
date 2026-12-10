package main

func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isSingleSymbol(c byte) bool {
	switch c {
	case '(', ')', '{', '}', ',', ';', '+', '-', '*', '/':
		return true
	}
	return false
}

func isOperatorStart(c byte) bool {
	return c == '=' || c == '!' || c == '<' || c == '>'
}

func Split(src string) []string {
	var lexemes []string
	buf := []byte{}

	flush := func() {
		if len(buf) > 0 {
			lexemes = append(lexemes, string(buf))
			buf = []byte{}
		}
	}

	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case isWhitespace(c):
			flush()
		case isSingleSymbol(c):
			flush()
			lexemes = append(lexemes, string(c))
		case isOperatorStart(c):
			flush()
			if i+1 < len(src) && src[i+1] == '=' {
				lexemes = append(lexemes, src[i:i+2])
				i++
			} else {
				lexemes = append(lexemes, string(c))
			}
		default:
			buf = append(buf, c)
		}
	}
	flush()
	return lexemes
}
