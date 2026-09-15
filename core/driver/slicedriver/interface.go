package slicedriver

type sliceStore[T any] interface {
	Len() int
	Get(i int) *T
	Set(i int, v *T)
	Append(v *T)
	Delete(i int)
	isNil() bool
}

type valueSliceStore[T any] struct {
	data *[]T
}

func (s valueSliceStore[T]) isNil() bool { return s.data == nil }

func (s valueSliceStore[T]) Len() int { return len(*s.data) }

func (s valueSliceStore[T]) Get(i int) *T { return &(*s.data)[i] }

func (s valueSliceStore[T]) Set(i int, v *T) { (*s.data)[i] = *v }

func (s valueSliceStore[T]) Append(v *T) { *s.data = append(*s.data, *v) }

func (s valueSliceStore[T]) Delete(i int) {
	d := *s.data
	*s.data = append(d[:i], d[i+1:]...)
}

type ptrSliceStore[T any] struct {
	data *[]*T
}

func (s ptrSliceStore[T]) isNil() bool { return s.data == nil }

func (s ptrSliceStore[T]) Len() int { return len(*s.data) }

func (s ptrSliceStore[T]) Get(i int) *T { return (*s.data)[i] } // may be nil

func (s ptrSliceStore[T]) Set(i int, v *T) { (*s.data)[i] = v }

func (s ptrSliceStore[T]) Append(v *T) { *s.data = append(*s.data, v) }

func (s ptrSliceStore[T]) Delete(i int) {
	d := *s.data
	*s.data = append(d[:i], d[i+1:]...)
}
