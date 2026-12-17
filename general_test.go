package heap_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/min1324/heap"
)

var testShortCap = 1 << 10

type Interface interface {
	Push(x any) (ok bool)
	Pop() (val any, ok bool)
	Remove(i int) (val any, ok bool)
	Top() (val any, ok bool)
	Len() int
	Cap() int
	Slice() []any
	Init(cap int, f func(a, b any) bool)
	BatchPush(vals ...any) (n int)
	BatchPop(count int) (vals []any)
}

func NewSliceTestInterface(cap int, f func(a, b any) bool) Interface {
	return heap.NewSlice(cap, f)
}

func NewTypeTestInterface(cap int, f func(a, b any) bool) Interface {
	return heap.NewType(cap, f)
}

func NewTopTestInterface(cap int, f func(a, b any) bool) Interface {
	return heap.NewTopK(cap, f)
}

func NewDTestInterface(cap int, f func(a, b any) bool) Interface {
	return heap.NewDHeap(4, cap, f)
}

func newFactor(h Interface, cap int, f func(a, b any) bool) Interface {
	switch reflect.TypeOf(h) {
	case reflect.TypeOf(&heap.SliceHeap{}):
		return NewSliceTestInterface(cap, f)
	case reflect.TypeOf(&heap.Type[any]{}):
		return NewTypeTestInterface(cap, f)
	case reflect.TypeOf(&heap.TopK[any]{}):
		return NewTopTestInterface(cap, f)
	case reflect.TypeOf(&heap.DHeap[any]{}):
		return NewDTestInterface(cap, f)
	}
	return nil
}

func perHeap(t *testing.T, f func(t *testing.T, h Interface)) {
	var testLess = func(a, b any) bool {
		return a.(int) < b.(int)
	}
	heaps := []Interface{
		&heap.SliceHeap{},
		&heap.Type[any]{},
		&heap.DHeap[any]{},
	}
	for _, heap := range heaps {
		heap.Init(testShortCap, testLess)
		t.Run(fmt.Sprintf("%T", heap), func(t *testing.T) {
			f(t, heap)
		})
	}
}

func TestHeap_Top(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		vals := []any{5, 4, 6, 3, 2}
		want := 2
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		t.Logf("len:%v,cap:%v", h.Len(), h.Cap())
		got, got2 := h.Top()
		// TODO: update the condition below to compare got with tt.want.
		if !got2 {
			t.Errorf("Top() = %v, want %v", got2, true)
		}
		if got != want {
			t.Errorf("Top() = %v, want %v", got, want)
		}
	})
}

func TestHeap_Pop(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		vals := []any{5, 4, 6, 3, 2}
		want := 2
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		t.Logf("len:%v,cap:%v", h.Len(), h.Cap())
		got, got2 := h.Pop()
		// TODO: update the condition below to compare got with tt.want.
		if !got2 {
			t.Errorf("Pop() = %v, want %v", got2, true)
		}
		if got != want {
			t.Errorf("Pop() = %v, want %v", got, want)
		}
	})
}

func TestHeap_PopAll(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		vals := []any{5, 4, 6, 3, 2}
		want := []any{2, 3, 4, 5, 6}
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		t.Logf("len:%v,cap:%v,%v", h.Len(), h.Cap(), h)
		hlen := h.Len()
		result := make([]any, 0, hlen)
		for i := 0; i < hlen; i++ {
			got, got2 := h.Pop()
			if !got2 {
				t.Errorf("Pop failed at index %d", i)
			}
			result = append(result, got)
		}
		if len(result) != len(want) {
			t.Errorf("PopAll(len) = %v, want %v", result, want)
		}
		for i, v := range result {
			if v != want[i] {
				t.Errorf("PopAll(%v) = %v, want %v", i, result, want)
			}
		}
	})
}

func TestHeap_Remove(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		vals := []any{5, 4, 6, 3, 2}
		want := 2
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		t.Logf("len:%v,cap:%v", h.Len(), h.Cap())
		hlen := h.Len()
		got, got2 := h.Remove(0)
		// TODO: update the condition below to compare got with tt.want.
		if !got2 {
			t.Errorf("Pop() = %v, want %v", got2, true)
		}
		if got != want {
			t.Errorf("Pop() = %v, want %v", got, want)
		}
		if h.Len() != hlen-1 {
			t.Errorf("Remove() = %v, want %v", h.Len(), hlen-1)
		}
	})
}

func TestHeap_Clone_SliceHeap(t *testing.T) {
	var h heap.SliceHeap
	h.Init(testShortCap, func(a, b any) bool {
		return a.(int) < b.(int)
	})
	vals := []any{5, 4, 6, 3, 2}
	want := []any{2, 3, 4, 5, 6}
	for i, v := range vals {
		if !h.Push(v) {
			t.Errorf("Push failed at index %d", i)
		}
	}
	t.Logf("len:%v,cap:%v", h.Len(), h.Cap())
	cp := h.Clone()
	if cp.Len() != h.Len() {
		t.Errorf("Clone() = %v, want %v", cp.Len(), h.Len())
	}
	if cp.Cap() != h.Cap() {
		t.Errorf("Clone() = %v, want %v", cp.Cap(), h.Cap())
	}
	clen := cp.Len()
	result := make([]any, 0, clen)
	for i := 0; i < clen; i++ {
		got, got2 := cp.Pop()
		if !got2 {
			t.Errorf("Pop failed at index %d", i)
		}
		result = append(result, got)
	}
	if len(result) != len(want) {
		t.Errorf("Slice() = %v, want %v", result, want)
	}
	for i, v := range result {
		if v != want[i] {
			t.Errorf("Slice() = %v, want %v", result, want)
		}
	}
}

func TestHeap_Clone_Type(t *testing.T) {
	var h heap.Type[any]
	h.Init(testShortCap, func(a, b any) bool {
		return a.(int) < b.(int)
	})
	vals := []any{5, 4, 6, 3, 2}
	want := []any{2, 3, 4, 5, 6}
	for i, v := range vals {
		if !h.Push(v) {
			t.Errorf("Push failed at index %d", i)
		}
	}
	t.Logf("len:%v,cap:%v", h.Len(), h.Cap())
	cp := h.Clone()
	if cp.Len() != h.Len() {
		t.Errorf("Clone() = %v, want %v", cp.Len(), h.Len())
	}
	if cp.Cap() != h.Cap() {
		t.Errorf("Clone() = %v, want %v", cp.Cap(), h.Cap())
	}
	clen := cp.Len()
	result := make([]any, 0, clen)
	for i := 0; i < clen; i++ {
		got, got2 := cp.Pop()
		if !got2 {
			t.Errorf("Pop failed at index %d", i)
		}
		result = append(result, got)
	}
	if len(result) != len(want) {
		t.Errorf("Slice() = %v, want %v", result, want)
	}
	for i, v := range result {
		if v != want[i] {
			t.Errorf("Slice() = %v, want %v", result, want)
		}
	}
}

func TestHeap_Slice(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		var cap = testShortCap
		vals := make([]any, cap)
		want := make([]any, cap)
		for i := 0; i < cap; i++ {
			vals[cap-1-i] = i
			want[i] = i
		}
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		result := h.Slice()
		if len(result) != len(want) {
			t.Errorf("Slice() = %v, want %v", len(result), len(want))
		}
		for i, v := range result {
			if v != want[i] {
				t.Errorf("Slice() = %v, want %v", result[i], want[i])
			}
		}
	})
}

func TestSliceHeap_BatchPush(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		tests := []struct {
			name string // description of this test case
			// Named input parameters for receiver constructor.
			cap int
			f   func(a any, b any) bool
			// Named input parameters for target function.
			pre   []any // 预存
			vals  []any
			want  int
			want2 []any
		}{
			// TODO: Add test cases.
			{
				name:  "正常",
				cap:   10,
				f:     func(a any, b any) bool { return a.(int) < b.(int) },
				vals:  []any{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				want:  10,
				want2: []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			},
			{
				name:  "超容量",
				cap:   10,
				f:     func(a any, b any) bool { return a.(int) < b.(int) },
				vals:  []any{12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
				want:  10,
				want2: []any{3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
			},
			{
				name:  "容量为0",
				cap:   0,
				f:     func(a any, b any) bool { return a.(int) < b.(int) },
				vals:  []any{11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				want:  11,
				want2: []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
			},
			{
				name:  "容量为0",
				cap:   0,
				f:     func(a any, b any) bool { return a.(int) < b.(int) },
				pre:   []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
				vals:  []any{21, 22, 23},
				want:  3,
				want2: []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := newFactor(h, tt.cap, tt.f)
				for i := range tt.pre {
					h.Push(tt.pre[i])
				}
				got := h.BatchPush(tt.vals...)
				// TODO: update the condition below to compare got with tt.want.
				if got != tt.want {
					t.Errorf("BatchPush(push) = %v, want %v", got, tt.want)
				}
				slices := h.Slice()
				if len(slices) != len(tt.want2) {
					t.Errorf("BatchPush(len) = %v, want %v", got, tt.want)
				}
				for i := 0; i < len(slices); i++ {
					if slices[i] != tt.want2[i] {
						t.Errorf("BatchPush(slice) = %v, want %v", slices[i], tt.want2[i])
					}
				}
			})
		}
	})
}

func TestSliceHeap_BatchPop(t *testing.T) {
	perHeap(t, func(t *testing.T, h Interface) {
		tests := []struct {
			name string // description of this test case
			// Named input parameters for receiver constructor.
			cap int
			f   func(a any, b any) bool
			// Named input parameters for target function.
			vals []any
			num  int
			want []any
		}{
			// TODO: Add test cases.
			{
				name: "正常",
				cap:  10,
				f:    func(a any, b any) bool { return a.(int) < b.(int) },
				vals: []any{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				num:  5,
				want: []any{1, 2, 3, 4, 5},
			},
			{
				name: "超容量",
				cap:  10,
				f:    func(a any, b any) bool { return a.(int) < b.(int) },
				vals: []any{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				num:  15,
				want: []any{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			},
			{
				name: "容量为0",
				cap:  0,
				f:    func(a any, b any) bool { return a.(int) < b.(int) },
				vals: []any{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				num:  5,
				want: []any{1, 2, 3, 4, 5},
			},
			{
				name: "num为0",
				cap:  0,
				f:    func(a any, b any) bool { return a.(int) < b.(int) },
				vals: []any{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
				num:  0,
				want: []any{},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				h := newFactor(h, tt.cap, tt.f)
				for _, v := range tt.vals {
					h.Push(v)
				}
				got := h.BatchPop(tt.num)
				// TODO: update the condition below to compare got with tt.want.
				if len(got) != len(tt.want) {
					t.Errorf("BatchPop(len) = %v, want %v", got, tt.want)
				}
				for i := 0; i < len(got); i++ {
					if got[i] != tt.want[i] {
						t.Errorf("BatchPop(pop) = %v, want %v", got, tt.want)
					}
				}
			})
		}
	})
}
