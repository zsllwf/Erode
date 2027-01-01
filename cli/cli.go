package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/zsllwf/Erode/erodelang"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: erode <source-file>")
		return
	}

	source, err := os.ReadFile(args[1])
	if err != nil {
		panic(err)
	}

	lexer := erodelang.NewLexer(strings.NewReader(string(source)))

	interpreter, err := erodelang.NewInterpreter(&lexer)
	if err != nil {
		panic(err)
	}

	erodelang.RegisterStandardLibrary(interpreter)

	interpreter.RegisterNative("prl", func(i *erodelang.Interpreter, args ...any) (any, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("prl expects atleast one argument")
		}

		fmt.Println(args...)
		return nil, nil
	})

	interpreter.RegisterNative("pr", func(i *erodelang.Interpreter, args ...any) (any, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("pr expects atleast one argument")
		}

		fmt.Print(args...)
		return nil, nil
	})

	interpreter.RegisterNative("esc", func(i *erodelang.Interpreter, args ...any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("esc expects one argument")
		}

		sequence, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("ansicolor expects a string")
		}

		return "\033[" + sequence, nil
	})

	if _, err := interpreter.Interpret(); err != nil {
		panic(err)
	}

	interpreter.Call("main") // Call the main function if it exists
}
