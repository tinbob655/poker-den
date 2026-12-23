package stubs

type CircularArray[T any] []T

func (a CircularArray[T]) Prev(index int) T {
	return a[(index-1+len(a))%len(a)]
}

func (a CircularArray[T]) Next(index int) T {
	return a[(index+1)%len(a)]
}
