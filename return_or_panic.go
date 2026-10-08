package function

func ReturnOrPanic[Return any](result Return, err error) Return {

	if err != nil {
		panic(err)
	}

	return result
}
