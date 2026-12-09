package heap

import (
	"container/heap"
	"sync"
	"sync/atomic"
)

type SliceHeap struct {
	mu   sync.Mutex
	flag atomic.Bool   // 初始化标志
	cap  atomic.Uint32 // 容量,如果为0表示无容量限制，防止内存泄漏使用最大容量 MaxCap
	len  atomic.Uint32 // 当前长度
	heap sliceEntry
}

func NewSlice(cap int, f func(a, b any) bool) *SliceHeap {
	var h SliceHeap
	h.Init(cap, f)
	return &h
}

func (h *SliceHeap) Init(cap int, f func(a, b any) bool) {
	if h.flag.Load() {
		return // already initialized
	}
	if f == nil {
		panic("heap SliceHeap: Init called with nil less function")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.flag.Load() {
		return // already initialized
	}
	if cap < 1 || cap > MaxCap {
		cap = 0
	}
	h.len.Store(0)
	h.cap.Store(uint32(cap))
	h.heap.Init(cap, f)
	h.flag.Store(true)
}

// Len implements [Interface].
func (h *SliceHeap) Len() int {
	return int(h.len.Load())
}

func (h *SliceHeap) Cap() int {
	return int(h.cap.Load())
}

func (h *SliceHeap) Empty() bool {
	return h.Len() == 0
}

func (h *SliceHeap) Full() bool {
	c := h.cap.Load()
	if c == 0 {
		return h.len.Load() == MaxCap // no cap
	}
	return h.len.Load() == c
}

func (h *SliceHeap) Pop() (val any, ok bool) {
	if h.Empty() {
		return nil, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return nil, false
	}
	val = heap.Pop(&h.heap)
	h.len.Store(uint32(h.heap.Len()))
	return val, true
}

func (h *SliceHeap) Push(x any) bool {
	if h.Full() {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Full() {
		return false
	}
	heap.Push(&h.heap, x)
	h.len.Store(uint32(h.heap.Len()))
	return true
}

func (h *SliceHeap) Remove(i int) (val any, loaded bool) {
	if i < 0 || i >= h.Len() {
		return nil, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if i < 0 || i >= h.Len() {
		return nil, false
	}
	val = heap.Remove(&h.heap, i)
	h.len.Store(uint32(h.heap.Len()))
	return val, true
}

func (h *SliceHeap) Top() (val any, ok bool) {
	if h.Empty() {
		return nil, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return nil, false
	}
	return h.heap.data[0], true
}
func (h *SliceHeap) Clone() *SliceHeap {
	cp := NewSlice(h.Cap(), h.heap.f)
	if h.Empty() {
		return cp
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return cp
	}
	cp.heap.data = make([]any, h.heap.Len())
	copy(cp.heap.data, h.heap.data)
	cp.len.Store(uint32(h.heap.Len()))
	cp.cap.Store(h.cap.Load())
	return cp
}

func (h *SliceHeap) Slice() []any {
	cp := h.Clone()
	clen := cp.Len()
	result := make([]any, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, heap.Pop(&cp.heap))
	}
	return result
}

// entry 实现 heap.Interface
type sliceEntry struct {
	f    func(i, j any) bool
	data []any
}

func (e *sliceEntry) Init(cap int, f func(i, j any) bool) {
	e.f = f
	e.data = make([]any, 0, cap)
}

func (e *sliceEntry) Len() int {
	return len(e.data)
}

func (e *sliceEntry) Swap(i, j int) {
	e.data[i], e.data[j] = e.data[j], e.data[i]
}

func (e *sliceEntry) Less(i, j int) bool {
	return e.f(e.data[i], e.data[j])
}

func (e *sliceEntry) Push(x any) {
	e.data = append(e.data, x)
}

func (e *sliceEntry) Pop() any {
	n := len(e.data) - 1
	if n < 0 {
		return nil
	}
	x := e.data[n]
	e.data[n] = nil // avoid memory leak
	e.data = e.data[0:n]
	return x
}
