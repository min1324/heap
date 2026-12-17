package heap

import (
	"sync"
	"sync/atomic"
)

// Type[T] 是一个线程安全的泛式堆实现。
type Type[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool // 初始化标志
	cap  atomic.Uint32
	len  atomic.Uint32
	heap typeEntry[T]
}

// NewType 创建一个新的 Type[T]。
func NewType[T any](cap int, f func(a, b T) bool) *Type[T] {
	var t Type[T]
	t.Init(cap, f)
	return &t
}

// Init 初始化 Type[T]。
// func 比较两个元素大小，如果 a < b 返回 true，则是最小堆
// 如果 a > b 返回 true，则是最大堆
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

// Len 返回 Type[T] 的长度。
func (t *Type[T]) Len() int {
	return int(t.len.Load())
}

// Cap 返回 Type[T] 的容量。
func (t *Type[T]) Cap() int {
	return int(t.cap.Load())
}

// Empty 返回 Type[T] 是否为空。
func (t *Type[T]) Empty() bool {
	return t.Len() == 0
}

// Full 返回 Type[T] 是否已满。
func (t *Type[T]) Full() bool {
	c := t.cap.Load()
	if c == 0 {
		return t.len.Load() == MaxCap
	}
	return t.len.Load() == c
}

// Push 向 Type[T] 中插入元素。如果堆已满返回false。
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

// Pop 弹出 Type[T] 的堆顶元素。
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

// Top 返回 Type[T] 的堆顶元素。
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

// Remove 删除 Type[T] 中的第 i 个元素，并返回该元素。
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

// Clone 返回 Type[T] 的副本。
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
	cp.flag.Store(true)
	return cp
}

// Slice 返回 Type[T] 的切片。
func (t *Type[T]) Slice() []T {
	cp := t.Clone()
	clen := cp.Len()
	result := make([]T, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, Pop(&cp.heap))
	}
	return result
}

// BatchPush 是一个批量插入堆元素的方法
func (h *Type[T]) BatchPush(vals ...T) int {
	if h.Full() {
		return 0
	}
	if len(vals) == 0 {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Full() {
		return 0
	}
	oldLen := h.heap.Len()
	n := len(vals)

	capLimit := int(h.cap.Load())
	if capLimit > 0 {
		letNum := h.Cap() - oldLen
		if n > letNum {
			n = letNum
		}
	}
	if capLimit > 0 && (n < capLimit>>3) && (n+oldLen < capLimit) {
		// vals小于 1/8 容量直接用push
		for i := 0; i < n; i++ {
			Push(&h.heap, vals[i])
		}
	} else {
		h.heap.data = append(h.heap.data, vals[:n]...)
		Init(&h.heap)
	}
	h.len.Store(uint32(h.heap.Len()))
	return n
}

// BatchPop 是一个批量弹出堆顶元素的方法
func (h *Type[T]) BatchPop(num int) []T {
	if h.Empty() || num < 1 {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return nil
	}
	hLen := h.heap.Len()
	if num > hLen {
		num = hLen
	}
	result := make([]T, 0, num)
	for i := 0; i < num; i++ {
		result = append(result, Pop(&h.heap))
	}
	h.len.Store(uint32(h.heap.Len()))
	return result
}

// ========================================================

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
