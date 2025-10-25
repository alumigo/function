package function

func NillableFactory[Target any](fn func() *Target) func(arg *Target) *Target {

	return func(arg *Target) *Target {

		if arg == nil {

			return fn()
		}

		return arg
	}

}
