package erodelang

import (
	"errors"
	"fmt"
)

type NativeFunc func(args ...any) error

type Interpreter struct {
	tokens  []Token
	pos     int
	natives map[string]NativeFunc
}

func NewInterpreter(l *Lexer) (*Interpreter, error) {
	tokens, err := l.ReadAllTokens()
	if err != nil {
		return nil, err
	}

	return &Interpreter{
		tokens:  tokens,
		natives: make(map[string]NativeFunc),
	}, nil
}

func (i *Interpreter) RegisterNative(name string, fn NativeFunc) {
	i.natives[name] = fn
}

func (i *Interpreter) current() Token {
	if i.pos >= len(i.tokens) {
		return Token{Type: EOF}
	}
	return i.tokens[i.pos]
}

func (i *Interpreter) advance() Token {
	token := i.current()
	i.pos++
	return token
}

func (i *Interpreter) expect(t TokenType) (Token, error) {
	token := i.advance()
	if token.Type != t {
		return Token{}, fmt.Errorf(
			"expected %s, got %s",
			t, token.Literal,
		)
	}
	return token, nil
}

func (i *Interpreter) skipEOL() {
	for i.current().Type == EOL || i.current().Type == COMMENT {
		i.advance()
	}
}

func (i *Interpreter) Interpret() (any, error) {
	for {
		i.skipEOL()

		if i.current().Type == EOF {
			return nil, nil
		}

		switch i.current().Type {
		case FUNCTION:
			if err := i.parseFunction(); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf(
				"unexpected token: %s",
				i.current().Literal,
			)
		}
	}
}

func (i *Interpreter) parseFunction() error {
	i.advance() // .f

	name, err := i.expect(IDENT)
	if err != nil {
		return err
	}

	// Input signature: ()
	if _, err = i.expect(LPAREN); err != nil {
		return err
	}
	if _, err = i.expect(RPAREN); err != nil {
		return err
	}

	// Output signature: ()
	if _, err = i.expect(LPAREN); err != nil {
		return err
	}
	if _, err = i.expect(RPAREN); err != nil {
		return err
	}

	if _, err = i.expect(LBRACE); err != nil {
		return err
	}

	for {
		i.skipEOL()

		switch i.current().Type {
		case RBRACE:
			i.advance()
			return nil

		case EOF:
			return errors.New("unterminated function body")

		case CALL:
			if name.Literal != "main" {
				return fmt.Errorf(
					"execution of non-main function %q is not supported yet",
					name.Literal,
				)
			}
			if err := i.parseCall(); err != nil {
				return err
			}

		default:
			return fmt.Errorf(
				"unexpected token in function: %s",
				i.current().Literal,
			)
		}
	}
}

func (i *Interpreter) parseCall() error {
	i.advance() // ?

	name, err := i.expect(IDENT)
	if err != nil {
		return err
	}

	if _, err = i.expect(LPAREN); err != nil {
		return err
	}

	var args []any

	for i.current().Type != RPAREN {
		token := i.advance()

		switch token.Type {
		case STRING:
			args = append(args, token.Literal)
		case INT:
			args = append(args, token.Literal)
		case FLOAT:
			args = append(args, token.Literal)
		default:
			return fmt.Errorf(
				"unsupported argument: %s",
				token.Literal,
			)
		}

		if i.current().Type == COMMA {
			i.advance()
		} else if i.current().Type != RPAREN {
			return errors.New("expected ',' or ')'")
		}
	}

	i.advance() // )

	if _, err = i.expect(SEMICOLON); err != nil {
		return err
	}

	fn, exists := i.natives[name.Literal]
	if !exists {
		return fmt.Errorf("undefined native function: %s", name.Literal)
	}

	return fn(args...)
}
