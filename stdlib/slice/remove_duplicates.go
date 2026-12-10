package slice

func RemoveDuplicates[T any, I comparable](input []T, id func(T) I) []T {
	uniqueValues := map[I]T{}
	return Filter(
		input,
		func(v T) bool {
			_, ok := uniqueValues[id(v)]
			if !ok {
				uniqueValues[id(v)] = v
			}
			return !ok
		},
	)
}
