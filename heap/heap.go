package heap

// Heap is a generic binary heap.
// If less(a, b) returns true, a is considered higher priority (comes out first).
// For a min-heap: less = func(a, b T) bool { return a < b }
// For a max-heap: less = func(a, b T) bool { return a > b }
type Heap[T any] struct {
	data []T
	less func(a, b T) bool
}

// New creates a heap using the given comparator.
func NewHeap[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{less: less}
}

// NewFrom builds a heap from an existing slice in O(n) via heapify.
func NewHeapFrom[T any](items []T, less func(a, b T) bool) *Heap[T] {
	h := &Heap[T]{data: make([]T, len(items)), less: less}
	copy(h.data, items)
	for i := len(h.data)/2 - 1; i >= 0; i-- {
		h.siftDown(i)
	}
	return h
}

// Len returns the number of elements.
func (h *Heap[T]) Len() int { return len(h.data) }

// IsEmpty reports whether the heap is empty.
func (h *Heap[T]) IsEmpty() bool { return len(h.data) == 0 }

// Push inserts an element in O(log n).
func (h *Heap[T]) Push(x T) {
	h.data = append(h.data, x)
	h.siftUp(len(h.data) - 1)
}

// Pop removes and returns the top element. Panics if empty.
func (h *Heap[T]) Pop() T {
	if len(h.data) == 0 {
		panic("heap: Pop from empty heap")
	}
	top := h.data[0]
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	h.data = h.data[:last]
	if len(h.data) > 0 {
		h.siftDown(0)
	}
	return top
}

// Peek returns the top element without removing it. Panics if empty.
func (h *Heap[T]) Peek() T {
	if len(h.data) == 0 {
		panic("heap: Peek from empty heap")
	}
	return h.data[0]
}

// siftUp moves element at i up to its correct position.
func (h *Heap[T]) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !h.less(h.data[i], h.data[parent]) {
			break
		}
		h.data[i], h.data[parent] = h.data[parent], h.data[i]
		i = parent
	}
}

// siftDown moves element at i down to its correct position.
func (h *Heap[T]) siftDown(i int) {
	n := len(h.data)
	for {
		left := 2*i + 1
		right := 2*i + 2
		smallest := i

		if left < n && h.less(h.data[left], h.data[smallest]) {
			smallest = left
		}
		if right < n && h.less(h.data[right], h.data[smallest]) {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}
