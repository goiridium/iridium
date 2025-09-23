package collections

type Set[T comparable] map[T]struct{}

func SetOf[T comparable](xs ...T) Set[T] {
	m := Set[T]{}
	for _, x := range xs {
		m[x] = struct{}{}
	}
	return m
}
