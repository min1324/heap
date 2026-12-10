package heap

import (
	"sync"
	"sync/atomic"
)

// =============================================================

// TopK is a heap of type T.
type TopK[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool // 初始化标志
	cap  atomic.Uint32
	len  atomic.Uint32
	top  atomic.Pointer[T]
	heap typeEntry[T]
}

func (h *TopK[T]) Init(cap int, f func(a, b T) bool) {
	if h.flag.Load() {
		return // already initialized
	}
	if cap < 1 {
		panic("heap topK[T]: invalid capacity")
	}
	if f == nil {
		panic("heap topK[T]: invalid compare function")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.flag.Load() {
		return // already initialized
	}
	h.len.Store(0)
	h.cap.Store(uint32(cap))
	h.heap.Init(cap, f)
	h.flag.Store(true)
}

// Len implements [Interface].
func (h *TopK[T]) Len() int {
	return int(h.len.Load())
}

func (h *TopK[T]) Cap() int {
	return int(h.cap.Load())
}

func (h *TopK[T]) Empty() bool {
	return h.Len() == 0
}

func (h *TopK[T]) Full() bool {
	return h.len.Load() == h.cap.Load()
}

func (h *TopK[T]) Push(x T) bool {
	if h.Full() {
		top := h.top.Load()
		if top != nil && !h.heap.f(*top, x) {
			return false
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Full() {
		top := h.top.Load()
		// x <= top 跳过
		if top != nil && !h.heap.f(*top, x) {
			return false
		}
		// x > top，替换堆顶
		n := h.heap.Len()
		h.heap.data[0] = x
		down(&h.heap, 0, n)
		// 更新堆顶
		h.top.Store(&h.heap.data[0])
		return true
	}
	// 没满，直接入堆
	Push(&h.heap, x)
	h.len.Store(uint32(h.heap.Len()))
	h.top.Store(&h.heap.data[0])
	return true
}

func (h *TopK[T]) Pop() (val T, ok bool) {
	if h.Empty() {
		return val, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return val, false
	}
	val = Pop(&h.heap)
	h.len.Store(uint32(h.heap.Len()))
	if h.heap.Len() > 0 {
		h.top.Store(&h.heap.data[0])
		return val, true
	}
	h.top.Store(nil)
	return val, true
}

func (h *TopK[T]) Top() (val T, ok bool) {
	if h.Empty() {
		return val, false
	}
	top := h.top.Load()
	if top == nil {
		return val, false
	}
	return *top, true
}

func (h *TopK[T]) Clone() *TopK[T] {
	var cp TopK[T]

	if h.Empty() {
		cp.Init(int(h.cap.Load()), h.heap.f)
		return &cp
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	cp.Init(int(h.cap.Load()), h.heap.f)
	if h.Empty() {
		return &cp
	}
	cp.heap.data = make([]T, h.heap.Len())
	copy(cp.heap.data, h.heap.data)
	cp.len.Store(uint32(h.heap.Len()))
	cp.cap.Store(h.cap.Load())
	cp.top.Store(&cp.heap.data[0])
	return &cp
}

func (h *TopK[T]) Slice() []T {
	cp := h.Clone()
	clen := cp.Len()
	result := make([]T, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, Pop(&cp.heap))
	}
	return result
}

func (h *TopK[T]) Remove(i int) (val T, loaded bool) {
	if i < 0 || i >= h.Len() {
		return val, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if i < 0 || i >= h.Len() {
		return val, false
	}
	val = Remove(&h.heap, i)
	h.len.Store(uint32(h.heap.Len()))
	return val, true
}
