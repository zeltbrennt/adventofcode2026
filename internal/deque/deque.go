// Package deque implements a deque with a circular buffer
package deque

const minCap = 8

type Deque[T any] struct {
	buf  []T
	head int // Index des ersten Elements
	size int // Anzahl der Elemente
}

func New[T any]() *Deque[T] {
	return &Deque[T]{}
}

func (d *Deque[T]) Len() int      { return d.size }
func (d *Deque[T]) IsEmpty() bool { return d.size == 0 }

// idx wandelt eine logische Position (0 = Front) in einen Slice-Index um.
// Nur aufrufen, wenn len(d.buf) > 0.
func (d *Deque[T]) idx(i int) int {
	return (d.head + i) % len(d.buf)
}

// grow wird nur aufgerufen, wenn der Puffer voll ist (size == len(buf)).
func (d *Deque[T]) grow() {
	newCap := minCap
	if len(d.buf) > 0 {
		newCap = len(d.buf) * 2
	}
	nb := make([]T, newCap)
	// Zwei Teilstücke: von head bis Ende, dann von Anfang bis head.
	n := copy(nb, d.buf[d.head:])
	copy(nb[n:], d.buf[:d.head])
	d.buf = nb
	d.head = 0
}

func (d *Deque[T]) PushBack(v T) {
	if d.size == len(d.buf) {
		d.grow()
	}
	d.buf[d.idx(d.size)] = v
	d.size++
}

func (d *Deque[T]) PushFront(v T) {
	if d.size == len(d.buf) {
		d.grow()
	}
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = v
	d.size++
}

func (d *Deque[T]) PopFront() (T, bool) {
	var zero T
	if d.size == 0 {
		return zero, false
	}
	v := d.buf[d.head]
	d.buf[d.head] = zero // Referenz freigeben, damit der GC aufräumen kann
	d.head = (d.head + 1) % len(d.buf)
	d.size--
	return v, true
}

func (d *Deque[T]) PopBack() (T, bool) {
	var zero T
	if d.size == 0 {
		return zero, false
	}
	i := d.idx(d.size - 1)
	v := d.buf[i]
	d.buf[i] = zero
	d.size--
	return v, true
}

func (d *Deque[T]) PeekFront() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.buf[d.head], true
}

func (d *Deque[T]) PeekBack() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.buf[d.idx(d.size-1)], true
}

// At liefert das i-te Element (0 = Front) in O(1) – das geht mit einer
// verketteten Liste nicht.
func (d *Deque[T]) At(i int) (T, bool) {
	if i < 0 || i >= d.size {
		var zero T
		return zero, false
	}
	return d.buf[d.idx(i)], true
}
