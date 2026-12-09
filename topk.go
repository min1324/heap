package heap

import (
	"sync"
	"sync/atomic"
)

type TopK[T any] struct {
	heap topK[T]
}

func NewTopK[T any](cap int, f func(a, b T) bool) *TopK[T] {
	var t TopK[T]
	t.heap.Init(cap, f)
	return &t
}

func (t *TopK[T]) Init(cap int, f func(a, b T) bool) {
	t.heap.Init(cap, f)
}

func (t *TopK[T]) Push(x T) {
	t.heap.Push(x)
}

func (t *TopK[T]) Pop() (val T, ok bool) {
	return t.heap.Pop()
}

func (t *TopK[T]) Top() (val T, ok bool) {
	return t.heap.Top()
}

func (t *TopK[T]) Len() int {
	return t.heap.Len()
}

func (t *TopK[T]) Cap() int {
	return t.heap.Cap()
}

func (t *TopK[T]) Full() bool {
	return t.heap.Full()
}

func (t *TopK[T]) Empty() bool {
	return t.heap.Empty()
}

// topK 最小堆实现只保留最大的k个元素
type topK[T any] struct {
	mu   sync.Mutex
	flag atomic.Bool       // 初始化标志
	f    func(a, b T) bool // 比较函数
	len  uint32
	cap  uint32
	top  atomic.Pointer[T] // the top element
	data []T
}

func (s *topK[T]) Swap(i, j int) {
	if i == j {
		return
	}
	s.data[i], s.data[j] = s.data[j], s.data[i]
}

func (s *topK[T]) Less(i, j int) bool {
	if i == j {
		return false
	}
	return s.f(s.data[i], s.data[j])
}

func (s *topK[T]) Init(cap int, f func(a, b T) bool) {
	if s.flag.Load() {
		return
	}
	if cap < 1 {
		panic("heap topK[T]: invalid capacity")
	}
	if f == nil {
		panic("heap topK[T]: invalid compare function")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.flag.Load() {
		return
	}
	s.len = 0
	s.f = f
	s.data = make([]T, cap)
	atomic.StoreUint32(&s.cap, uint32(cap))
	s.flag.Store(true)
}

func (s *topK[T]) Len() int {
	return int(atomic.LoadUint32(&s.len))
}

func (s *topK[T]) Cap() int {
	return int(atomic.LoadUint32(&s.cap))
}

func (s *topK[T]) Full() bool {
	return atomic.LoadUint32(&s.len) == atomic.LoadUint32(&s.cap)
}

func (s *topK[T]) Empty() bool {
	return atomic.LoadUint32(&s.len) == 0
}

func (s *topK[T]) Push(x T) {
	curTop := s.top.Load()
	if curTop != nil && !s.f(*curTop, x) && s.Full() {
		// 不大于堆顶，并且堆已满
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Full() {
		curTop = s.top.Load()
		if curTop != nil && !s.f(*curTop, x) {
			return
		}
		// 堆满了，并且x大于堆顶，替换堆顶元素
		n := s.Len()
		s.data[0] = x
		down(s, 0, n)
		s.top.Store(&s.data[0])
		return
	}
	// 堆未满直接入堆
	n := s.Len()
	s.data[n] = x
	atomic.AddUint32(&s.len, 1)
	up(s, n)
	s.top.Store(&s.data[0])
}

func (s *topK[T]) Pop() (val T, ok bool) {
	if s.Empty() {
		return val, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Empty() {
		return val, false
	}
	// 取出头部元素，然后交换到尾部，再进行down操作
	val = s.data[0]
	atomic.AddUint32(&s.len, ^uint32(0))
	n := s.Len()
	if n > 0 {
		s.Swap(0, int(n))
		down(s, 0, int(n))
	}
	// 删除尾部元素
	var zero T
	s.data[n] = zero

	// 更新堆顶
	s.top.Store(&s.data[0])
	return val, true
}

func (s *topK[T]) Top() (val T, ok bool) {
	if s.Empty() {
		return val, false
	}
	top := s.top.Load()
	if top == nil {
		return val, false
	}
	return *top, true
}

func (s *topK[T]) Clone() *topK[T] {
	if s.Empty() {
		var cp topK[T]
		cp.Init(s.Cap(), s.f)
		return &cp
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var cp topK[T]
	cp.Init(s.Cap(), s.f)
	if s.Empty() {
		return &cp
	}
	copy(cp.data, s.data)
	cp.len = s.len
	cp.cap = s.cap
	cp.top.Store(&cp.data[0])
	return &cp
}

func (s *topK[T]) Slice() []T {
	newT := s.Clone()
	result := make([]T, 0, newT.Len())
	for newT.Len() > 0 {
		val, ok := newT.Pop()
		if ok {
			result = append(result, val)
		}
	}
	return result
}
