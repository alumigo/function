package function

func OrPanic[Return any](result Return, err error) Return {

	if err != nil {
		panic(err)
	}

	return result
}
