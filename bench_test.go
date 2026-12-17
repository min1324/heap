package heap_test

import (
	"testing"

	"github.com/min1324/heap"
)

var (
	stressShortCap = 1 << 6
	stressLongCap  = 1 << 16
)

var stressLess = func(a, b any) bool {
	return a.(int) < b.(int)
}

func bPop1(b *testing.B, h Interface) {
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Pop()
	}
}

func bPopm(b *testing.B, h Interface) {
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			h.Pop()
		}
	})
}

func bpush1(b *testing.B, h Interface) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
}

func bpushm(b *testing.B, h Interface) {
	b.ResetTimer()
	b.RunParallel(func(p *testing.PB) {
		i := 0
		for p.Next() {
			h.Push(i)
			i++
		}
	})
}

func bpushPopm(b *testing.B, h Interface) {
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	b.RunParallel(func(p *testing.PB) {
		i := 0
		for p.Next() {
			h.Push(i)
			h.Pop()
			i++
		}
	})
}

func bSlice(b *testing.B, h Interface) {
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			_ = h.Slice()
		}
	})
}

// ===========================================
func BenchmarkPop1_SliceHeap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bPop1(b, &h)
}

func BenchmarkPopm_SliceHeap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bPopm(b, &h)
}
func BenchmarkPush1_SliceHeap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bpush1(b, &h)
}

func BenchmarkPushm_SliceHeap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bpushm(b, &h)
}

func BenchmarkPushPopm_SliceHeap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bpushPopm(b, &h)
}

func BenchmarkPop1_Slice_Heap(b *testing.B) {
	var h heap.SliceHeap
	h.Init(stressShortCap, stressLess)
	bSlice(b, &h)
}

// ===========================================
func BenchmarkPop1_MapHeap(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bPop1(b, &h)
}

func BenchmarkPopm_MapHeap(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bPopm(b, &h)
}
func BenchmarkPush1_MapHeap(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bpush1(b, &h)
}

func BenchmarkPushm_MapHeap(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bpushm(b, &h)
}

func BenchmarkPushPopm_MapHeap(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bpushPopm(b, &h)
}
func BenchmarkPop1_Slice_Type(b *testing.B) {
	var h heap.Type[any]
	h.Init(stressShortCap, stressLess)
	bSlice(b, &h)
}

// ===========================================
func BenchmarkPop1_TopK(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bPop1(b, &h)
}

func BenchmarkPopm_TopK(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bPopm(b, &h)
}
func BenchmarkPush1_TopK(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bpush1(b, &h)
}

func BenchmarkPushm_TopK(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bpushm(b, &h)
}

func BenchmarkPushPopm_TopK(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bpushPopm(b, &h)
}

func BenchmarkPop1_Slice_Top(b *testing.B) {
	var h heap.TopK[any]
	h.Init(stressShortCap, stressLess)
	bSlice(b, &h)
}
