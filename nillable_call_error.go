package function

func NillableCallError[Target any, Result any](arg *Target, fn func(Target) Result) (res Result) {

	if arg != nil {
		return fn(*arg)
	}

	return res

}
