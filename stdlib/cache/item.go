package cache

type item[T any] struct {
	Value     T
	TTL       int
	CreatedAt int64
}

func newItem[T any](value T) *item[T] {
	return &item[T]{
		Value: value,
	}
}
