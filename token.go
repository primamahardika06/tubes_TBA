package main

type Token string

const (
	KW_INT    Token = "KW_INT"
	KW_IF     Token = "KW_IF"
	KW_ELSE   Token = "KW_ELSE"
	KW_WHILE  Token = "KW_WHILE"
	KW_RETURN Token = "KW_RETURN"
	ID        Token = "ID"
	INT_LIT   Token = "INT_LIT"
	ASSIGN    Token = "ASSIGN"
	REL_OP    Token = "REL_OP"
	ARITH_OP  Token = "ARITH_OP"
	LPAREN    Token = "LPAREN"
	RPAREN    Token = "RPAREN"
	LBRACE    Token = "LBRACE"
	RBRACE    Token = "RBRACE"
	COMMA     Token = "COMMA"
	SEMI      Token = "SEMI"
)
