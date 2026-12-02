package helper

func ConditionSelect[T any](condition bool, trueResult, falseResult T) T {
	if condition {
		return trueResult
	}
	return falseResult
}

func LazySelect[T any](condition bool, trueFn, falseFn func() T) T {
	if condition {
		return trueFn()
	}
	return falseFn()
}
