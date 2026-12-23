package stubs

import "encoding/json"

type CircularArray[T any] struct {
	Data []T
}

func (a *CircularArray[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Data)
}

func (a *CircularArray[T]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &a.Data)
}

func (a *CircularArray[T]) Append(item T) {
	a.Data = append(a.Data, item)
}

func (a *CircularArray[T]) Prev(index int) T {
	newIndex := (index - 1 + len(a.Data)) & len(a.Data)
	return a.Data[newIndex]
}

func (a *CircularArray[T]) Next(index int) T {
	newIndex := (index + 1) % len(a.Data)
	return a.Data[newIndex]
}
