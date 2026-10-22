package function

func Constant[A any](a A) func() A {
	return func() A {
		return a
	}
}

func Constant2[A, B any](a A, b B) func() (A, B) {
	return func() (A, B) {
		return a, b
	}
}
