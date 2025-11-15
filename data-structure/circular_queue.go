package main

// CircularQueue represents a fixed-size circular queue
type CircularQueue struct {
	items    []int // Array to store queue elements
	front    int   // Index of front element
	rear     int   // Index where next element will be inserted
	size     int   // Current number of elements
	capacity int   // Maximum capacity
}

// NewCircularQueue creates a new circular queue with the given capacity
func NewCircularQueue(capacity int) *CircularQueue {
	return &CircularQueue{
		items:    make([]int, capacity),
		front:    0,
		rear:     0,
		size:     0,
		capacity: capacity,
	}
}

// Enqueue adds an element to the rear of the queue
// Returns true if successful, false if queue is full
func (q *CircularQueue) Enqueue(value int) bool {
	// Check if queue is full
	if q.IsFull() {
		return false
	}
	
	// Add element at rear position
	q.items[q.rear] = value
	
	// Move rear pointer circularly using modulo
	// This wraps around: if rear is at end, it goes back to 0
	q.rear = (q.rear + 1) % q.capacity
	
	// Increment size
	q.size++
	
	return true
}

// Dequeue removes and returns the front element from the queue
// Returns (value, true) if successful, (0, false) if queue is empty
func (q *CircularQueue) Dequeue() (int, bool) {
	// Check if queue is empty
	if q.IsEmpty() {
		return 0, false
	}
	
	// Get element at front position
	value := q.items[q.front]
	
	// Move front pointer circularly using modulo
	q.front = (q.front + 1) % q.capacity
	
	// Decrement size
	q.size--
	
	return value, true
}

// Peek returns the front element without removing it
// Returns (value, true) if successful, (0, false) if queue is empty
func (q *CircularQueue) Peek() (int, bool) {
	// Check if queue is empty
	if q.IsEmpty() {
		return 0, false
	}
	
	// Return element at front without modifying queue
	return q.items[q.front], true
}

// IsEmpty returns true if the queue is empty
func (q *CircularQueue) IsEmpty() bool {
	return q.size == 0
}

// IsFull returns true if the queue is full
func (q *CircularQueue) IsFull() bool {
	return q.size == q.capacity
}