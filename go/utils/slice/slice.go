package slice

func IndexConstant[T any](elem T) func(int) T {
	return func(i int) T {
		return elem
	}
}

func Index0ToN(i int) int {
	return i
}

func InitSlice[T any](length int, funcIndex func(int) T) []T {
	var res []T = make([]T, length)
	for i := range length {
		res[i] = funcIndex(i)
	}
	return res
}
