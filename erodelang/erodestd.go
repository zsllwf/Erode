package erodelang

import "fmt"

func RegisterStandardLibrary(i *Interpreter) {

	i.RegisterNative("eqv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("eqv expects two arguments")
		}
		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("eqv expects two strings")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		return va == vb, nil
	})

	i.RegisterNative("eqvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("eqvl expects two arguments")
		}
		a, ok1 := args[0].(string)
		b := args[1]
		if !ok1 {
			return nil, fmt.Errorf("eqvl expects a string as the first argument")
		}

		va, ok1 := i.variables[a]
		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		return va == b, nil
	})

	i.RegisterNative("eqcv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("eqcv expects two arguments")
		}
		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("eqcv expects two strings")
		}

		va, ok1 := i.contexts[len(i.contexts)-1][a]
		vb, ok2 := i.contexts[len(i.contexts)-1][b]
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		return va == vb, nil
	})

	i.RegisterNative("eqcvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("eqcvl expects two arguments")
		}
		a, ok1 := args[0].(string)
		b := args[1]
		if !ok1 {
			return nil, fmt.Errorf("eqcvl expects a string as the first argument")
		}

		va, ok1 := i.contexts[len(i.contexts)-1][a]
		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		return va == b, nil
	})

	i.RegisterNative("eq", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("eq expects two arguments")
		}

		return args[0] == args[1], nil
	})

	i.RegisterNative("add", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("add expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("add expects two integers")
		}
		return a + b, nil
	})

	i.RegisterNative("addvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("add expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("add expects two integers")
		}
		return a + b, nil
	})

	i.RegisterNative("sub", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("sub expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("sub expects two integers")
		}
		return a - b, nil
	})

	i.RegisterNative("mul", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("mul expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("mul expects two integers")
		}
		return a * b, nil
	})

	i.RegisterNative("div", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("div expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("div expects two integers")
		}
		if b == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return a / b, nil
	})

	i.RegisterNative("mod", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("mod expects two arguments")
		}

		a, ok1 := args[0].(int)
		b, ok2 := args[1].(int)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("mod expects two integers")
		}
		if b == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}
		return a % b, nil
	})
	i.RegisterNative("addv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("addv expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("addv expects two variables")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		vaInt, ok1 := va.(int)
		vbInt, ok2 := vb.(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		return vaInt + vbInt, nil
	})

	i.RegisterNative("subv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("subv expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("subv expects two variables")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		vaInt, ok1 := va.(int)
		vbInt, ok2 := vb.(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		return vaInt - vbInt, nil
	})

	i.RegisterNative("mulv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("mulv expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("mulv expects two variables")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		vaInt, ok1 := va.(int)
		vbInt, ok2 := vb.(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		return vaInt * vbInt, nil
	})

	i.RegisterNative("divv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("divv expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("divv expects two variables")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		vaInt, ok1 := va.(int)
		vbInt, ok2 := vb.(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		if vbInt == 0 {
			return nil, fmt.Errorf("division by zero")
		}

		return vaInt / vbInt, nil
	})

	i.RegisterNative("modv", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("modv expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(string)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("modv expects two variables")
		}

		va, ok1 := i.variables[a]
		vb, ok2 := i.variables[b]

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables not found")
		}

		vaInt, ok1 := va.(int)
		vbInt, ok2 := vb.(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		if vbInt == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}

		return vaInt % vbInt, nil
	})

	i.RegisterNative("addvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("addvl expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("addvl expects one variable and one integer")
		}

		va, ok1 := i.variables[a]

		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		vaInt, ok1 := va.(int)
		vbInt := b

		if !ok1 {
			return nil, fmt.Errorf("one or both variables are not integers")
		}

		return vaInt + vbInt, nil
	})

	i.RegisterNative("subvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("subvl expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("subvl expects one variable and one integer")
		}

		va, ok1 := i.variables[a]
		vb := b

		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		vaInt, ok1 := va.(int)
		vbInt := vb

		if !ok1 {
			return nil, fmt.Errorf("variable is not an integer")
		}

		return vaInt - vbInt, nil
	})

	i.RegisterNative("mulvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("mulvl expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("mulvl expects one variable and one integer")
		}

		va, ok1 := i.variables[a]
		vb := b

		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		vaInt, ok1 := va.(int)
		vbInt := vb

		if !ok1 {
			return nil, fmt.Errorf("variable is not an integer")
		}

		return vaInt * vbInt, nil
	})

	i.RegisterNative("divvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("divvl expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("divvl expects one variable and one integer")
		}

		va, ok1 := i.variables[a]
		vb := b

		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		vaInt, ok1 := va.(int)
		vbInt := vb

		if !ok1 {
			return nil, fmt.Errorf("variable is not an integer")
		}

		if vbInt == 0 {
			return nil, fmt.Errorf("division by zero")
		}

		return vaInt / vbInt, nil
	})

	i.RegisterNative("modvl", func(i *Interpreter, args ...any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("modvl expects two arguments")
		}

		a, ok1 := args[0].(string)
		b, ok2 := args[1].(int)

		if !ok1 || !ok2 {
			return nil, fmt.Errorf("modvl expects one variable and one integer")
		}

		va, ok1 := i.variables[a]
		vb := b

		if !ok1 {
			return nil, fmt.Errorf("variable not found")
		}

		vaInt, ok1 := va.(int)
		vbInt := vb

		if !ok1 {
			return nil, fmt.Errorf("variable is not an integer")
		}

		if vbInt == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}

		return vaInt % vbInt, nil
	})

}
