package function

func NillableCall[Target any](arg *Target, fn func(Target)) {

	if arg != nil {
		fn(*arg)
	}

}
