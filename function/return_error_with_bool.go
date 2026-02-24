package function

func ReturnErrorWithBool[Return any](result Return, err error) (Return, bool, error) {

	return result, err == nil, err
}
