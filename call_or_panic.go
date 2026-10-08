package function

func CallOrPanic[Return any](fn func() (Return, error)) Return {

	result, err := fn()
	if err != nil {
		panic(err)
	}

	return result
}

func CallOrPanic1[Return any, Arg1 any](
	fn func(Arg1) (Return, error),
	arg1 Arg1,
) Return {

	return CallOrPanic(func() (Return, error) {
		return fn(arg1)
	})
}

func CallOrPanic2[Return any, Arg1 any, Arg2 any](
	fn func(Arg1, Arg2) (Return, error),
	arg1 Arg1,
	arg2 Arg2,
) Return {

	return CallOrPanic(func() (Return, error) {
		return fn(arg1, arg2)
	})
}

func CallOrPanicArgs[Return any, Arg any](
	fn func(...Arg) (Return, error),
	args []Arg,
) Return {

	return CallOrPanic(func() (Return, error) {
		return fn(args...)
	})
}
