package erodelang // ERODE 1.0: for loops, pfft, use recursive functions instead. It's a functional programming language, not an imperative one.

import (
	"errors"
	"fmt"
)

const dbg = false

type NativeFunc func(i *Interpreter, args ...any) (any, error)

type Function struct {
	Name    string
	Inputs  []string
	Outputs []string
	Body    []Token
}

type Interpreter struct {
	tokens    []Token
	variables map[string]any
	functions map[string]Function
	contexts  []map[string]any
	pos       int
	natives   map[string]NativeFunc
}

func NewInterpreter(l *Lexer) (*Interpreter, error) {
	tokens, err := l.ReadAllTokens()
	if err != nil {
		return nil, err
	}

	i := &Interpreter{
		tokens:    tokens,
		variables: make(map[string]any),
		functions: make(map[string]Function),
		natives:   make(map[string]NativeFunc),
	}

	i.RegisterNative("let", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("let expects two arguments")
		}

		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("let expects a string as the first argument")
		}

		i.variables[name] = args[1]
		return nil, nil
	})

	i.RegisterNative("get", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("get expects one argument")
		}

		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("get expects a string as the first argument")
		}

		if _, exists := i.variables[name]; !exists {
			return nil, fmt.Errorf("variable %q not found", name)
		}

		return i.variables[name], nil
	})

	i.RegisterNative("letc", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("letc expects two arguments")
		}

		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("letc expects a string as the first argument")
		}

		err := i.SetContext(name, args[1])
		return nil, err // if err is nil, it'll return nil anyways
	})

	i.RegisterNative("getc", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("getc expects one argument")
		}

		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("getc expects a string as the first argument")
		}

		return i.GetContext(name)
	})

	return i, nil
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

	fn := Function{Name: name.Literal}

	// Read signature (inputs and outputs)
	// first (
	if _, err = i.expect(LPAREN); err == nil {
		// read until )
		for i.current().Type != RPAREN {
			input, err := i.expect(IDENT)
			if err != nil {
				return err
			}
			fn.Inputs = append(fn.Inputs, input.Literal)

			if i.current().Type == COMMA {
				i.advance() // ,
			} else if i.current().Type != RPAREN {
				return errors.New("expected ',' or ')'")
			}
		}
		i.advance() // )
	}

	// then the second (
	if _, err = i.expect(LPAREN); err == nil {
		// read until )
		for i.current().Type != RPAREN {
			output, err := i.expect(IDENT)
			if err != nil {
				return err
			}
			fn.Outputs = append(fn.Outputs, output.Literal)

			if i.current().Type == COMMA {
				i.advance() // ,
			} else if i.current().Type != RPAREN {
				return errors.New("expected ',' or ')'")
			}
		}
		i.advance() // )
	}

	if _, err = i.expect(LBRACE); err != nil {
		return err
	}

	var body []Token
	depth := 1

	for depth > 0 {
		token := i.advance()

		switch token.Type {
		case EOF:
			return errors.New("unterminated function body")
		case LBRACE:
			depth++
		case RBRACE:
			depth--
		}

		if depth > 0 {
			body = append(body, token)
		}
	}

	fn.Body = body

	i.functions[name.Literal] = fn

	return nil
}

func (i *Interpreter) parseExpression() (any, error) {
	token := i.advance()

	switch token.Type {
	case STRING:
		return token.Literal, nil

	case INT:
		return token.Literal, nil

	case FLOAT:
		return token.Literal, nil

	case CALL:
		i.pos--
		return i.parseCall()

	case TRUE:
		return true, nil

	case FALSE:
		return false, nil

	default:
		return nil, fmt.Errorf(
			"unsupported expression: %s",
			token.Literal,
		)
	}
}

func (i *Interpreter) parseCall() (any, error) {
	i.advance() // ?

	name, err := i.expect(IDENT)
	if err != nil {
		return nil, err
	}

	if _, err = i.expect(LPAREN); err != nil {
		return nil, err
	}

	var args []any

	for i.current().Type != RPAREN {
		arg, err := i.parseExpression()
		if err != nil {
			return nil, err
		}

		args = append(args, arg)

		if i.current().Type == COMMA {
			i.advance()
		} else if i.current().Type != RPAREN {
			return nil, errors.New("expected ',' or ')'")
		}
	}

	i.advance() // )

	result, err := i.Call(name.Literal, args...)
	if dbg {
		fmt.Printf("Returned from %s: %#v, error: %v\n", name.Literal, result, err)
	}
	return result, err

}

func (i *Interpreter) executeFunction(fn Function) (any, error) {
	previousTokens := i.tokens
	previousPos := i.pos

	i.tokens = append(fn.Body, Token{Type: EOF})
	i.pos = 0

	defer func() {
		i.tokens = previousTokens
		i.pos = previousPos
	}()

	for {
		i.skipEOL()

		switch i.current().Type {
		case EOF:
			return nil, nil

		case CALL:
			if _, err := i.parseCall(); err != nil {
				return nil, err
			}

			if _, err := i.expect(SEMICOLON); err != nil {
				return nil, err
			}

		case IF:
			if err := i.parseIf(false); err != nil {
				return nil, err
			}

		case IFNOT:
			if err := i.parseIf(true); err != nil {
				return nil, err
			}

		case RETURN:
			i.advance() // return

			// if no value, just return nil

			if i.current().Type == SEMICOLON {
				i.advance() // ;
				return nil, nil
			}

			// get values if there are any
			values := []any{}
			for i.current().Type != SEMICOLON && i.current().Type != EOF {
				value, err := i.parseExpression()
				if err != nil {
					return nil, err
				}
				values = append(values, value)
			}

			if _, err := i.expect(SEMICOLON); err != nil {
				return nil, err
			}

			return values, nil

		default:
			return nil, fmt.Errorf(
				"unexpected token in function: %s",
				i.current().Literal,
			)
		}
	}
}

func (i *Interpreter) Call(name string, args ...any) (any, error) {
	if dbg {
		fmt.Println("Call:", name)
	}
	if fn, exists := i.natives[name]; exists {
		return fn(i, args...)
	}

	fn, exists := i.functions[name]
	if !exists {
		return nil, fmt.Errorf("undefined function: %s", name)
	}

	if len(args) != len(fn.Inputs) {
		return nil, fmt.Errorf("function %q takes %d arguments, not %d", name, len(fn.Inputs), len(args))
	}

	// new context
	ctx := make(map[string]any)

	// associate each argument with its corresponding input name
	for idx, inputName := range fn.Inputs {
		ctx[inputName] = args[idx]
	}

	// push the new context onto the stack
	i.contexts = append(i.contexts, ctx)

	defer func() {
		i.contexts = i.contexts[:len(i.contexts)-1]
	}()

	return i.executeFunction(fn)
}

func (i *Interpreter) SetContext(name string, value any) error {
	if dbg {
		fmt.Println("SetContext:", name, value)
		fmt.Println("Contexts:", len(i.contexts))
	}

	if len(i.contexts) == 0 {
		return errors.New("no active function context")
	}

	i.contexts[len(i.contexts)-1][name] = value
	return nil
}

func (i *Interpreter) GetContext(name string) (any, error) {
	if len(i.contexts) == 0 {
		return nil, errors.New("no active function context")
	}

	value, exists := i.contexts[len(i.contexts)-1][name]
	if !exists {
		return nil, fmt.Errorf("context variable %q not found", name)
	}

	return value, nil
}

func (i *Interpreter) parseIf(not bool) error {
	i.advance()

	if _, err := i.expect(LPAREN); err != nil {
		return err
	}

	condition, err := i.parseExpression()
	if err != nil {
		return err
	}

	if _, err := i.expect(RPAREN); err != nil {
		return err
	}

	if _, err := i.expect(LBRACE); err != nil {
		return err
	}

	var body []Token
	depth := 1

	for depth > 0 {
		token := i.advance()

		switch token.Type {
		case EOF:
			return errors.New("unterminated if body")
		case LBRACE:
			depth++
		case RBRACE:
			depth--
		}

		if depth > 0 {
			body = append(body, token)
		}
	}
	conditionBool, ok := condition.(bool)
	if !ok {
		return fmt.Errorf("if condition must be boolean, got %T", condition)
	}

	if conditionBool != not {
		_, err := i.executeWithLastContext(body)
		if err != nil {
			return err
		}
	}

	return nil
}

func (i *Interpreter) executeWithLastContext(toks []Token) (any, error) {
	if dbg {
		fmt.Println("executeWithLastContext:", toks)
	}

	if len(i.contexts) == 0 {
		return nil, errors.New("no active function context")
	}

	uid := fmt.Sprintf("@@_T%d", len(i.functions))

	fn := Function{Name: uid, Body: toks}

	return i.executeFunction(fn)
}
