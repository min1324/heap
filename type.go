package heap

import (
	"sync"
	"sync/atomic"
)

// Type is a heap of type T.
type Type[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool // 初始化标志
	cap  atomic.Uint32
	len  atomic.Uint32
	heap typeEntry[T]
}

func NewType[T any](cap int, f func(a, b T) bool) *Type[T] {
	var t Type[T]
	t.Init(cap, f)
	return &t
}

func (t *Type[T]) Init(cap int, f func(a, b T) bool) {
	if t.flag.Load() {
		return // already initialized
	}
	if f == nil {
		panic("heap Type[T]: Init called with nil less function")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.flag.Load() {
		return // already initialized
	}
	if cap < 1 || cap > MaxCap {
		cap = 0
	}
	t.len.Store(0)
	t.cap.Store(uint32(cap))
	t.heap.Init(cap, f)
	t.flag.Store(true)
}

// Len implements [Interface].
func (t *Type[T]) Len() int {
	return int(t.len.Load())
}

func (t *Type[T]) Cap() int {
	return int(t.cap.Load())
}

func (t *Type[T]) Empty() bool {
	return t.Len() == 0
}

func (t *Type[T]) Full() bool {
	c := t.cap.Load()
	if c == 0 {
		return t.len.Load() == MaxCap
	}
	return t.len.Load() == c
}

func (t *Type[T]) Pop() (val T, ok bool) {
	if t.Empty() {
		return val, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Empty() {
		return val, false
	}
	val = Pop(&t.heap)
	t.len.Store(uint32(t.heap.Len()))
	return val, true
}

func (t *Type[T]) Push(x T) bool {
	if t.Full() {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Full() {
		return false
	}
	Push(&t.heap, x)
	t.len.Store(uint32(t.heap.Len()))
	return true
}

func (t *Type[T]) Remove(i int) (val T, loaded bool) {
	if i < 0 || i >= t.Len() {
		return val, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if i < 0 || i >= t.Len() {
		return val, false
	}
	val = Remove(&t.heap, i)
	t.len.Store(uint32(t.heap.Len()))
	return val, true
}

func (t *Type[T]) Top() (val T, ok bool) {
	if t.Empty() {
		return val, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Empty() {
		return val, false
	}
	val = t.heap.data[0]
	return val, true
}

func (t *Type[T]) Clone() *Type[T] {
	cp := NewType(t.Cap(), t.heap.f)
	if t.Empty() {
		return cp
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Empty() {
		return cp
	}
	cp.heap.data = make([]T, t.heap.Len())
	copy(cp.heap.data, t.heap.data)
	cp.len.Store(uint32(t.heap.Len()))
	cp.cap.Store(t.cap.Load())
	return cp
}

func (t *Type[T]) Slice() []T {
	cp := t.Clone()
	clen := cp.Len()
	result := make([]T, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, Pop(&cp.heap))
	}
	return result
}

// typeEntry implements [Interface].
type typeEntry[T any] struct {
	f    func(i, j T) bool
	data []T
}

func (e *typeEntry[T]) Init(cap int, f func(i, j T) bool) {
	e.f = f
	e.data = make([]T, 0, cap)
}

func (e *typeEntry[T]) Len() int {
	return len(e.data)
}

func (e *typeEntry[T]) Swap(i, j int) {
	e.data[i], e.data[j] = e.data[j], e.data[i]
}

func (e *typeEntry[T]) Less(i, j int) bool {
	return e.f(e.data[i], e.data[j])
}

func (e *typeEntry[T]) Push(x T) {
	e.data = append(e.data, x)
}

func (e *typeEntry[T]) Pop() T {
	n := len(e.data) - 1
	if n < 0 {
		var zero T
		return zero
	}
	x := e.data[n]
	var zero T
	e.data[n] = zero // avoid memory leak
	e.data = e.data[0:n]
	return x
}
