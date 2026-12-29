// Generic double ended queue implemented as ring buffer
package deque

import (
	"fmt"
)

// Deque is a generic double-ended queue backed by a ring buffer.
type Deque[T any] struct {
	buf   []T
	head  int // index of the front element
	size  int // number of elements currently stored
}

// New creates an empty deque with the given initial capacity.
func NewDeque[T any](capacity int) *Deque[T] {
	if capacity < 1 {
		capacity = 1
	}
	return &Deque[T]{buf: make([]T, capacity)}
}

// Len returns the number of elements.
func (d *Deque[T]) Len() int { return d.size }

// Cap returns the current buffer capacity (not necessarily the element count).
func (d *Deque[T]) Cap() int { return len(d.buf) }

// IsEmpty reports whether the deque is empty.
func (d *Deque[T]) IsEmpty() bool { return d.size == 0 }

// Clear removes all elements, retaining the underlying buffer.
func (d *Deque[T]) Clear() {
	var zero T
	for i := 0; i < d.size; i++ {
		d.buf[(d.head+i)%len(d.buf)] = zero
	}
	d.head = 0
	d.size = 0
}

// PushBack appends x to the back.
func (d *Deque[T]) PushBack(x T) {
	d.growIfFull()
	d.buf[(d.head+d.size)%len(d.buf)] = x
	d.size++
}

// PushFront prepends x to the front.
func (d *Deque[T]) PushFront(x T) {
	d.growIfFull()
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = x
	d.size++
}

// PopFront removes and returns the front element. Panics if empty.
func (d *Deque[T]) PopFront() T {
	if d.size == 0 {
		panic("deque: PopFront from empty deque")
	}
	var zero T
	x := d.buf[d.head]
	d.buf[d.head] = zero
	d.head = (d.head + 1) % len(d.buf)
	d.size--
	return x
}

// PopBack removes and returns the back element. Panics if empty.
func (d *Deque[T]) PopBack() T {
	if d.size == 0 {
		panic("deque: PopBack from empty deque")
	}
	var zero T
	idx := (d.head + d.size - 1) % len(d.buf)
	x := d.buf[idx]
	d.buf[idx] = zero
	d.size--
	return x
}

// Front returns the front element without removing it. Panics if empty.
func (d *Deque[T]) Front() T {
	if d.size == 0 {
		panic("deque: Front from empty deque")
	}
	return d.buf[d.head]
}

// Back returns the back element without removing it. Panics if empty.
func (d *Deque[T]) Back() T {
	if d.size == 0 {
		panic("deque: Back from empty deque")
	}
	return d.buf[(d.head+d.size-1)%len(d.buf)]
}

// At returns the element at logical index i (0 = front). Panics if out of range.
func (d *Deque[T]) At(i int) T {
	if i < 0 || i >= d.size {
		panic(fmt.Sprintf("deque: index %d out of range [0,%d)", i, d.size))
	}
	return d.buf[(d.head+i)%len(d.buf)]
}

// Set overwrites the element at logical index i. Panics if out of range.
func (d *Deque[T]) Set(i int, x T) {
	if i < 0 || i >= d.size {
		panic(fmt.Sprintf("deque: index %d out of range [0,%d)", i, d.size))
	}
	d.buf[(d.head+i)%len(d.buf)] = x
}

// Items returns the elements as a new slice in front-to-back order.
func (d *Deque[T]) Items() []T {
	out := make([]T, d.size)
	for i := 0; i < d.size; i++ {
		out[i] = d.buf[(d.head+i)%len(d.buf)]
	}
	return out
}

// growIfFull doubles capacity when size == len(buf).
func (d *Deque[T]) growIfFull() {
	if d.size < len(d.buf) {
		return
	}
	newCap := len(d.buf) * 2
	if newCap == 0 {
		newCap = 1
	}
	d.resize(newCap)
}

// resize reallocates the buffer to newCap, preserving element order.
func (d *Deque[T]) resize(newCap int) {
	newBuf := make([]T, newCap)
	for i := 0; i < d.size; i++ {
		newBuf[i] = d.buf[(d.head+i)%len(d.buf)]
	}
	d.buf = newBuf
	d.head = 0
}
