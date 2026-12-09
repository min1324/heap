package heap_test

import (
	"fmt"
	"heap"
	"testing"
)

var testShortCap = 1 << 6

type Interface interface {
	Push(x any) (ok bool)
	Pop() (val any, ok bool)
	Remove(i int) (val any, ok bool)
	Top() (val any, ok bool)
	Len() int
	Cap() int
	Slice() []any
	Init(cap int, f func(a, b any) bool)
}

func perHeap(t *testing.T, f func(t *testing.T, h Interface)) {
	var testLess = func(a, b any) bool {
		return a.(int) < b.(int)
	}
	heaps := []Interface{
		&heap.SliceHeap{},
		&heap.Type[any]{},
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
		vals := []any{5, 4, 6, 3, 2}
		want := []any{2, 3, 4, 5, 6}
		for i, v := range vals {
			if !h.Push(v) {
				t.Errorf("Push failed at index %d", i)
			}
		}
		t.Logf("len:%v,cap:%v,%v", h.Len(), h.Cap(), h)
		result := h.Slice()
		if len(result) != len(want) {
			t.Errorf("Slice() = %v, want %v", result, want)
		}
		for i, v := range result {
			if v != want[i] {
				t.Errorf("Slice() = %v, want %v", result, want)
			}
		}
	})
}
