package heap

import (
	"sync"
	"sync/atomic"
)

// =============================================================

// TopK 是一个堆，容量为 cap，堆顶为最小值或者最大值，根据 f 函数决定
// f(a, b) 返回 true，表示 a < b，则堆为最小堆
// f(a, b) 返回 true，表示 a > b，则堆为最大堆
// Push 时，如果堆未满直接入堆，如果堆已满，且 f(top,x) 返回 true，则替换堆顶
type TopK[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool // 初始化标志
	cap  atomic.Uint32
	len  atomic.Uint32
	top  atomic.Pointer[T]
	heap typeEntry[T]
}

func NewTopK[T any](cap int, f func(a, b T) bool) *TopK[T] {
	h := &TopK[T]{}
	h.Init(cap, f)
	return h
}

// Init 初始化，cap为堆保留的容量，f为比较函数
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

// Len 返回堆中元素个数
func (h *TopK[T]) Len() int {
	return int(h.len.Load())
}

// Cap 返回堆的容量
func (h *TopK[T]) Cap() int {
	return int(h.cap.Load())
}

// Empty 返回堆是否为空
func (h *TopK[T]) Empty() bool {
	return h.Len() == 0
}

// Full 返回堆是否已满
func (h *TopK[T]) Full() bool {
	return h.len.Load() == h.cap.Load()
}

// Push 入堆，如果堆已满，且 f(top,x) 返回 true，则替换堆顶
// 返回 true 表示入堆成功，返回 false 表示入堆失败
func (h *TopK[T]) Push(x T) bool {
	if h.Full() {
		top := h.top.Load()
		// x <= top 跳过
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

// Pop 出堆，返回堆顶元素，如果堆为空，返回 false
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

// Peek 返回堆顶元素，如果堆为空，返回 false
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

// Remove 删除堆中第 i 个元素，返回删除的元素，如果 i 超出范围，返回 false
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

// Clone 返回堆的副本
func (h *TopK[T]) Clone() *TopK[T] {
	var cp TopK[T]
	if h.Empty() {
		cp.Init(int(h.cap.Load()), h.heap.f)
		return &cp
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	// 锁内，确保堆不变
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

// Slice 返回堆的切片
func (h *TopK[T]) Slice() []T {
	cp := h.Clone()
	clen := cp.Len()
	result := make([]T, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, Pop(&cp.heap))
	}
	return result
}

// BatchPush 是一个批量插入堆元素的方法
func (h *TopK[T]) BatchPush(vals ...T) int {
	if len(vals) == 0 {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	available := h.Cap() - h.Len()
	num := len(vals)
	if available < num {
		num = available
	}
	pushNum := 0
	for i := 0; i < num; i++ {
		Push(&h.heap, vals[i])
		pushNum++
		h.len.Store(uint32(h.heap.Len()))
		h.top.Store(&h.heap.data[0])
	}
	for i := num; i < len(vals); i++ {
		top := h.top.Load()
		// x <= top 跳过
		if top != nil && !h.heap.f(*top, vals[i]) {
			continue
		}
		// x > top，替换堆顶
		n := h.heap.Len()
		h.heap.data[0] = vals[i]
		down(&h.heap, 0, n)
		// 更新堆顶
		h.top.Store(&h.heap.data[0])
		pushNum++
	}
	return pushNum
}

// BatchPop 是一个批量弹出堆顶元素的方法
func (h *TopK[T]) BatchPop(num int) []T {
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
