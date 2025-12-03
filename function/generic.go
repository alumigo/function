package function

func Generic[T any]() T {

	return *new(T)
}
