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

	interpreter.RegisterNative("pr", func(args ...any) error {
		if len(args) != 1 {
			return fmt.Errorf("pr expects one argument")
		}

		fmt.Println(args[0])
		return nil
	})

	if _, err := interpreter.Interpret(); err != nil {
		panic(err)
	}
}
