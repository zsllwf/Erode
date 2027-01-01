package erodelang

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type TokenType string

const (
	ILLEGAL = TokenType("ILLEGAL")
	EOF     = TokenType("EOF")
	EOL     = TokenType("EOL")

	// Identifiers + literals
	IDENT  = TokenType("IDENT")  // add, foobar, x, y, ...
	INT    = TokenType("INT")    // 1343456
	FLOAT  = TokenType("FLOAT")  // 3.14
	STRING = TokenType("STRING") // "foobar"

	// Operators
	ASSIGN   = TokenType("=")
	PLUS     = TokenType("+")
	MINUS    = TokenType("-")
	BANG     = TokenType("!")
	ASTERISK = TokenType("*")
	SLASH    = TokenType("/")

	LT = TokenType(".<")
	GT = TokenType(".>")

	EQ     = TokenType("==")
	NOT_EQ = TokenType("!=")

	// Delimiters
	COMMA     = TokenType(",")
	SEMICOLON = TokenType(";")

	LPAREN   = TokenType("(")
	RPAREN   = TokenType(")")
	LBRACE   = TokenType("{")
	RBRACE   = TokenType("}")
	LBRACKET = TokenType("[")
	RBRACKET = TokenType("]")

	// Keywords
	FUNCTION = TokenType(".f")
	LET      = TokenType(".let")
	TRUE     = TokenType(".yes")
	FALSE    = TokenType(".no")
	IF       = TokenType(".if")
	ELSE     = TokenType(".else")
	RETURN   = TokenType("<-")

	CALL = TokenType("?")

	COMMENT = TokenType("#")
)

type Token struct {
	Type    TokenType
	Literal string
}

type Lexer struct {
	code bufio.Reader
}

func NewLexer(r io.Reader) Lexer {
	return Lexer{code: *bufio.NewReader(r)}
}

func (l *Lexer) read() (rune, error) {
	c, _, err := l.code.ReadRune()
	return c, err
}

func (l *Lexer) unread() error {
	return l.code.UnreadRune()
}

func (l *Lexer) ReadToken() (Token, error) {
	c, err := l.read()
	if err == io.EOF {
		return Token{Type: EOF}, nil
	}
	if err != nil {
		return Token{}, err
	}

	if c == ' ' || c == '\t' || c == '\r' {
		return l.ReadToken()
	}

	if c == '\n' {
		return Token{Type: EOL, Literal: "\n"}, nil
	}

	if unicode.IsLetter(c) || c == '_' {
		var b strings.Builder
		b.WriteRune(c)

		for {
			c, err = l.read()
			if err != nil {
				break
			}
			if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '_' {
				_ = l.unread()
				break
			}
			b.WriteRune(c)
		}

		return Token{Type: IDENT, Literal: b.String()}, nil
	}

	if unicode.IsDigit(c) {
		var b strings.Builder
		b.WriteRune(c)
		isFloat := false

		for {
			c, err = l.read()
			if err != nil {
				break
			}

			if unicode.IsDigit(c) {
				b.WriteRune(c)
			} else if c == '.' && !isFloat {
				isFloat = true
				b.WriteRune(c)
			} else {
				_ = l.unread()
				break
			}
		}

		if isFloat {
			return Token{Type: FLOAT, Literal: b.String()}, nil
		}
		return Token{Type: INT, Literal: b.String()}, nil
	}

	if c == '"' {
		var b strings.Builder
		b.WriteRune(c)

		escaped := false
		for {
			ch, err := l.read()
			if err != nil {
				return Token{}, fmt.Errorf("unterminated string")
			}

			b.WriteRune(ch)

			if ch == '"' && !escaped {
				break
			}

			if ch == '\\' && !escaped {
				escaped = true
			} else {
				escaped = false
			}
		}

		value, err := strconv.Unquote(b.String())
		if err != nil {
			return Token{}, err
		}

		return Token{Type: STRING, Literal: value}, nil
	}

	if c == '.' {
		var b strings.Builder
		b.WriteRune(c)

		for {
			ch, err := l.read()
			if err != nil {
				break
			}
			if !unicode.IsLetter(ch) {
				_ = l.unread()
				break
			}
			b.WriteRune(ch)
		}

		literal := b.String()

		switch literal {
		case ".f":
			return Token{Type: FUNCTION, Literal: literal}, nil
		case ".let":
			return Token{Type: LET, Literal: literal}, nil
		case ".yes":
			return Token{Type: TRUE, Literal: literal}, nil
		case ".no":
			return Token{Type: FALSE, Literal: literal}, nil
		case ".if":
			return Token{Type: IF, Literal: literal}, nil
		case ".else":
			return Token{Type: ELSE, Literal: literal}, nil
		case ".<":
			return Token{Type: LT, Literal: literal}, nil
		case ".>":
			return Token{Type: GT, Literal: literal}, nil
		default:
			return Token{Type: ILLEGAL, Literal: literal}, nil
		}
	}

	switch c {
	case '?':
		return Token{Type: CALL, Literal: "?"}, nil
	case '<':
		ch, err := l.read()
		if err == nil && ch == '-' {
			return Token{Type: RETURN, Literal: "<-"}, nil
		}
		if err == nil {
			_ = l.unread()
		}
		return Token{Type: ILLEGAL, Literal: string(c)}, nil
	case '=':
		ch, err := l.read()
		if err == nil && ch == '=' {
			return Token{Type: EQ, Literal: "=="}, nil
		}
		if err == nil {
			_ = l.unread()
		}
		return Token{Type: ASSIGN, Literal: "="}, nil
	case '!':
		ch, err := l.read()
		if err == nil && ch == '=' {
			return Token{Type: NOT_EQ, Literal: "!="}, nil
		}
		if err == nil {
			_ = l.unread()
		}
		return Token{Type: BANG, Literal: "!"}, nil
	case '+':
		return Token{Type: PLUS, Literal: "+"}, nil
	case '-':
		return Token{Type: MINUS, Literal: "-"}, nil
	case '*':
		return Token{Type: ASTERISK, Literal: "*"}, nil
	case '/':
		return Token{Type: SLASH, Literal: "/"}, nil
	case ',':
		return Token{Type: COMMA, Literal: ","}, nil
	case ';':
		return Token{Type: SEMICOLON, Literal: ";"}, nil
	case '(':
		return Token{Type: LPAREN, Literal: "("}, nil
	case ')':
		return Token{Type: RPAREN, Literal: ")"}, nil
	case '{':
		return Token{Type: LBRACE, Literal: "{"}, nil
	case '}':
		return Token{Type: RBRACE, Literal: "}"}, nil
	case '[':
		return Token{Type: LBRACKET, Literal: "["}, nil
	case ']':
		return Token{Type: RBRACKET, Literal: "]"}, nil
	case '#':
		for {
			ch, err := l.read()
			if err != nil || ch == '\n' {
				break
			}
		}
		return Token{Type: COMMENT, Literal: "#"}, nil
	default:
		return Token{Type: ILLEGAL, Literal: string(c)}, nil
	}
}

func (l *Lexer) ReadAllTokens() ([]Token, error) {
	var tokens []Token

	for {
		token, err := l.ReadToken()
		if err != nil {
			return tokens, err
		}

		tokens = append(tokens, token)

		if token.Type == EOF {
			break
		}
	}

	return tokens, nil
}
