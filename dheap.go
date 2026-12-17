package heap

import (
	"sort"
	"sync"
	"sync/atomic"
)

// D-堆
// 对于任意的 d > 1，D-堆都是堆的一种，其中每个父节点最多有 d 个子节点。
//
// 任意的节点 i,其父节点为:(i-1)/d,其子节点为:d*i+1,...,d*i+d
// 0 节点为堆根节点
// 0 节点子节点为：0*d+1,...,0*d+d = 1,...,d
type DHeap[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool
	d    int
	heap typeEntry[T]
	len  atomic.Uint32
	cap  atomic.Uint32
}

// NewDHeap 创建一个新的 DHeap[T]。
func NewDHeap[T any](D int, cap int, f func(a, b T) bool) *DHeap[T] {
	if D < 2 {
		panic("heap DHeap[T]: D must be greater than 1")
	}
	var t DHeap[T]
	t.InitD(D, cap, f)
	return &t
}

// Init 初始化 D 为 4 的堆
func (t *DHeap[T]) Init(cap int, f func(a, b T) bool) {
	t.InitD(4, cap, f)
}

// InitD 初始化 DHeap[T]。
// func 比较两个元素大小，如果 a < b 返回 true，则是最小堆
// 如果 a > b 返回 true，则是最大堆
func (t *DHeap[T]) InitD(D int, cap int, f func(a, b T) bool) {
	if t.flag.Load() {
		return // already initialized
	}
	if f == nil {
		panic("heap DHeap[T]: Init called with nil less function")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.flag.Load() {
		return // already initialized
	}
	if cap < 1 || cap > MaxCap {
		cap = 0
	}
	t.d = D
	t.len.Store(0)
	t.cap.Store(uint32(cap))
	t.heap.Init(cap, f)
	t.flag.Store(true)
}

// Len 返回 DHeap[T] 的长度。
func (t *DHeap[T]) Len() int {
	return int(t.len.Load())
}

// Cap 返回 DHeap[T] 的容量。
func (t *DHeap[T]) Cap() int {
	return int(t.cap.Load())
}

// Empty 返回 DHeap[T] 是否为空。
func (t *DHeap[T]) Empty() bool {
	return t.Len() == 0
}

// Full 返回 DHeap[T] 是否已满。
func (t *DHeap[T]) Full() bool {
	c := t.cap.Load()
	if c == 0 {
		return t.len.Load() == MaxCap
	}
	return t.len.Load() == c
}

// Push 向 DHeap[T] 中插入元素。如果堆已满返回false。
func (t *DHeap[T]) Push(x T) bool {
	if t.Full() {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Full() {
		return false
	}
	PushD(&t.heap, x, t.d)
	t.len.Store(uint32(t.heap.Len()))
	return true
}

// Pop 弹出 DHeap[T] 的堆顶元素。
func (t *DHeap[T]) Pop() (val T, ok bool) {
	if t.Empty() {
		return val, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Empty() {
		return val, false
	}
	val = PopD(&t.heap, t.d)
	t.len.Store(uint32(t.heap.Len()))
	return val, true
}

// Top 返回 DHeap[T] 的堆顶元素。
func (t *DHeap[T]) Top() (val T, ok bool) {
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

// Remove 删除 DHeap[T] 中的第 i 个元素，并返回该元素。
func (t *DHeap[T]) Remove(i int) (val T, loaded bool) {
	if i < 0 || i >= t.Len() {
		return val, false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if i < 0 || i >= t.Len() {
		return val, false
	}
	val = RemoveD(&t.heap, i, t.d)
	t.len.Store(uint32(t.heap.Len()))
	return val, true
}

// Clone 返回 DHeap[T] 的副本。
func (t *DHeap[T]) Clone() *DHeap[T] {
	cp := NewDHeap(t.d, t.Cap(), t.heap.f)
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
	cp.d = t.d
	cp.flag.Store(true)
	return cp
}

// Slice 返回 DHeap[T] 的切片。
func (t *DHeap[T]) Slice() []T {
	cp := t.Clone()
	clen := cp.Len()
	result := make([]T, 0, clen)
	for i := 0; i < clen; i++ {
		result = append(result, PopD(&cp.heap, t.d))
	}
	return result
}

// BatchPush 是一个批量插入堆元素的方法
func (h *DHeap[T]) BatchPush(vals ...T) int {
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
			PushD(&h.heap, vals[i], h.d)
		}
	} else {
		h.heap.data = append(h.heap.data, vals[:n]...)
		InitD(&h.heap, h.d)
	}
	h.len.Store(uint32(h.heap.Len()))
	return n
}

// BatchPop 是一个批量弹出堆顶元素的方法
func (h *DHeap[T]) BatchPop(num int) []T {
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
		result = append(result, PopD(&h.heap, h.d))
	}
	h.len.Store(uint32(h.heap.Len()))
	return result
}

// DHeap 调整函数

// InitD D-堆初始化
// The complexity is O(n) where n = h.Len().
func InitD[T any](h Interface[T], D int) {
	// heapify
	n := h.Len()
	if n < 2 {
		return
	}
	for i := (n - 2) / D; i >= 0; i-- {
		downD(h, i, n, D)
	}
}

// PushD D-堆插入元素
// The complexity is O(logd N) where n = h.Len().
func PushD[T any](h Interface[T], x T, D int) {
	h.Push(x)
	upD(h, h.Len()-1, D)
}

// PopD  D-堆弹出堆顶元素
// The complexity is O(dlogd n) where n = h.Len().
// Pop is equivalent to RemoveD(h, 0).
func PopD[T any](h Interface[T], D int) T {
	n := h.Len() - 1
	h.Swap(0, n)
	downD(h, 0, n, D)
	return h.Pop()
}

// RemoveD D-堆删除元素
// The complexity is O(dlogd n) where n = h.Len().
func RemoveD[T any](h Interface[T], i int, D int) T {
	n := h.Len() - 1
	if n != i {
		h.Swap(i, n)
		if !downD(h, i, n, D) {
			upD(h, i, D)
		}
	}
	return h.Pop()
}

// FixD D-堆修复元素
// The complexity is O(dlogd n) where n = h.Len().
func FixD[T any](h Interface[T], i int, D int) {
	if !downD(h, i, h.Len(), D) {
		upD(h, i, D)
	}
}

// 从i开始向上调整堆,i>0
func upD(h sort.Interface, i int, D int) {
	for i > 0 {
		p := (i - 1) / D // parent
		if p == i || !h.Less(i, p) {
			break
		}
		h.Swap(i, p)
		i = p
	}
}

// 从i开始向下调整堆,i<n
func downD(h sort.Interface, i, n int, D int) bool {
	parent := i
	for {
		firstChild := parent*D + 1
		if firstChild >= n || firstChild < 0 {
			// 边界条件,start < 0 after int overflow
			break
		}
		lastChild := parent*D + D
		if lastChild >= n {
			// 边界条件
			lastChild = n - 1
		}
		best := parent // 用parent作为最值
		for idx := firstChild; idx <= lastChild; idx++ {
			if h.Less(idx, best) {
				best = idx
			}
		}
		if best == parent {
			// 没有变化，说明儿子都比父亲大，不用调整了
			break
		}
		h.Swap(parent, best)
		parent = best
	}
	return parent > i
}
