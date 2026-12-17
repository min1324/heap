package heap

import (
	"container/heap"
	"sync"
	"sync/atomic"
)

// SliceHeap 是一个线程安全的切片堆实现。
type SliceHeap struct {
	mu   sync.Mutex
	flag atomic.Bool   // 初始化标志
	cap  atomic.Uint32 // 容量,如果为0表示无容量限制，防止内存泄漏使用最大容量 MaxCap
	heap sliceEntry
}

// NewSlice 创建一个新的切片堆。
func NewSlice(cap int, f func(a, b any) bool) *SliceHeap {
	var h SliceHeap
	h.Init(cap, f)
	return &h
}

// Init 初始化切片堆。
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
	h.cap.Store(uint32(cap))
	h.heap.Init(cap, f)
	h.flag.Store(true)
}

// Len 返回堆的长度。
func (h *SliceHeap) Len() int {
	return h.heap.Len()
}

// Cap 返回堆的容量。
func (h *SliceHeap) Cap() int {
	return int(h.cap.Load())
}

// Empty 返回堆是否为空。
func (h *SliceHeap) Empty() bool {
	return h.Len() == 0
}

// Full 返回堆是否已满。
func (h *SliceHeap) Full() bool {
	c := h.cap.Load()
	if c == 0 {
		return h.Len() == MaxCap // no cap
	}
	return h.Len() == int(c)
}

// Push 向堆中添加一个元素。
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
	return true
}

// Pop 从堆中弹出并返回顶部元素。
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
	return val, true
}

// Top 返回堆的顶部元素。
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

// Remove 从堆中删除指定位置的元素。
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
	return val, true
}

// Clone 返回堆的一个副本。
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
	cp.cap.Store(h.cap.Load())
	return cp
}

// Slice 返回堆的一个切片副本。
func (h *SliceHeap) Slice() []any {
	cp := h.Clone()
	clen := cp.Len()
	result := make([]any, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, heap.Pop(&cp.heap))
	}
	return result
}

// BatchPush 批量向堆中添加元素。
func (h *SliceHeap) BatchPush(vals ...any) int {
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
	oldLen := h.Len()
	n := len(vals)

	capLimit := int(h.cap.Load())
	if capLimit > 0 {
		letNum := h.Cap() - oldLen
		if n > letNum {
			n = letNum
		}
	}
	// 对于少量元素，直接用push插入
	if (n < h.Len()>>2) && (n+oldLen < cap(h.heap.data)) {
		for i := 0; i < n; i++ {
			Push(&h.heap, vals[i])
		}
	} else {
		h.heap.data = append(h.heap.data, vals[:n]...)
		Init(&h.heap)
	}
	return n
}

// BatchPop 批量从堆中弹出元素。
func (h *SliceHeap) BatchPop(num int) []any {
	if h.Empty() || num < 1 {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Empty() {
		return nil
	}
	hLen := h.Len()
	if num > hLen {
		num = hLen
	}
	result := make([]any, 0, num)
	for i := 0; i < num; i++ {
		result = append(result, heap.Pop(&h.heap))
	}
	return result
}

// sliceEntry 实现 heap.Interface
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
