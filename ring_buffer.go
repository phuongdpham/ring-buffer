package main

import "sync/atomic"

const (
	CacheLinePad = 64
)

type RingBuffer[T any] struct {
	buffer []T
	mask   uint64

	_pad0 [CacheLinePad]byte

	write uint64

	_pad1 [CacheLinePad]byte

	read uint64

	_pad2 [CacheLinePad]byte
}

func NewRingBuffer[T any](size uint64) *RingBuffer[T] {
	if size&(size-1) != 0 {
		panic("size must be a power of two")
	}
	return &RingBuffer[T]{
		buffer: make([]T, size),
		mask:   size - 1,
	}
}

func (rb *RingBuffer[T]) Write(value T) bool {
	write := atomic.LoadUint64(&rb.write)
	read := atomic.LoadUint64(&rb.read)

	if write-read >= uint64(len(rb.buffer)) {
		return false // buffer is full
	}

	rb.buffer[rb.write&rb.mask] = value

	atomic.StoreUint64(&rb.write, write+1)

	return true
}

func (rb *RingBuffer[T]) Read() (T, bool) {
	read := atomic.LoadUint64(&rb.read)
	write := atomic.LoadUint64(&rb.write)

	if write == read {
		var zero T
		return zero, false // buffer is empty
	}

	value := rb.buffer[rb.read&rb.mask]

	atomic.StoreUint64(&rb.read, read+1)

	return value, true
}
