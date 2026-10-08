package function

func MakeMap[Key comparable, Value any]() map[Key]Value {

	return make(map[Key]Value)
}
