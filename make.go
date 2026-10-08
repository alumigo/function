package function

func Make[T any]() T {

	return *new(T)
}
