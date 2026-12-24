package stubs

import "encoding/json"

type CircularIndex struct {
	value      int
	loopLength int
}

func NewCircularIndex(length int) CircularIndex {
	return CircularIndex{
		value:      0,
		loopLength: length,
	}
}

func (c *CircularIndex) Get() int {
	return c.value
}

func (c *CircularIndex) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.value)
}

func (c *CircularIndex) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &c.value)
}

func (c *CircularIndex) Increment() {
	c.value = (c.value + 1) % c.loopLength
}

func (c *CircularIndex) Decrement() {
	c.value = ((c.value - 1) + c.loopLength) % c.loopLength
}

func (c *CircularIndex) IncrementSafe() int {
	val := c.value
	return (val + 1) % c.loopLength
}

func (c *CircularIndex) DecrementSafe() int {
	val := c.value
	return ((val - 1) + c.loopLength) % c.loopLength
}
