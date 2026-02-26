// Package queue provides a minimal FIFO queue implementation
// specialized for storing 2D integer coordinates.
//
// It is primarily intended for algorithms such as Breadth-First Search (BFS)
// where a simple first-in-first-out data structure is required.
package queue

// Queue represents a FIFO (first-in-first-out) queue of 2D integer pairs.
//
// The zero value of Queue is ready to use, but New is provided
// for explicit initialization.
type Queue[T any] struct {
	items []T
}

// New returns a pointer to an initialized Queue.
func New[T any]() *Queue[T] {
	return &Queue[T]{}
}

// IsEmpty reports whether the queue contains no elements.
//
// Time complexity: O(1).
func (q *Queue[T]) IsEmpty() bool {
	return len(q.items) == 0
}

// Enqueue adds v to the back of the queue.
//
// Time complexity: amortized O(1).
func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

// Dequeue removes and returns the element at the front of the queue.
//
// It panics if the queue is empty.
//
// Time complexity: O(n), due to slice re-slicing.
func (q *Queue[T]) Dequeue() T {
	if q.IsEmpty() {
		panic("Dequeue on empty queue")
	}
	first := q.items[0]
	q.items = q.items[1:]
	return first
}
