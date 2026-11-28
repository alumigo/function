package function

// change name to Must
func ReturnOrPanic[Return any](result Return, err error) Return {

	if err != nil {
		panic(err)
	}

	return result
}
