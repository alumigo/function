package function

func New[T any]() func() *T {

	return func() *T {
		return new(T)
	}
}
