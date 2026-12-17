package heap_test

import (
	"fmt"
	"testing"

	"github.com/min1324/heap"
)

// func TestHeap_Main(t *testing.T) {
// 	main()
// 	t.Fail()
// }

// func main() {
// 	// 定义比较函数：如果 a > b 返回 true，则是最大堆
// 	maxHeapFunc := func(a, b int) bool {
// 		return a > b
// 	}

// 	// 创建一个容量为 10 的整型最大堆
// 	h := heap.NewType[int](10, maxHeapFunc)

// 	// 向堆中插入元素
// 	h.Push(10)
// 	h.Push(20)
// 	h.Push(5)

// 	// 查看堆顶元素
// 	if val, ok := h.Top(); ok {
// 		fmt.Printf("堆顶元素: %d\n", val) // 输出: 堆顶元素: 20
// 	}

// 	// 弹出元素（按从大到小的顺序弹出）
// 	for !h.Empty() {
// 		val, _ := h.Pop()
// 		fmt.Printf("弹出: %d\n", val)
// 	}
// 	// 堆顶元素: 20
// 	// 弹出: 20
// 	// 弹出: 10
// 	// 弹出: 5
// 	hu64 := heap.NewType(10, func(a, b string) bool {
// 		return a < b
// 	})
// 	hu64.Push("hello ")
// 	hu64.Push("world ")
// 	for !hu64.Empty() {
// 		val, _ := hu64.Pop()
// 		fmt.Printf("弹出: %s\n", val)
// 	}
// 	// 弹出: hello
// 	// 弹出: world
// }

func TestTopK_Push(t *testing.T) {
	type T = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cap  int
		add  []T
		want []T
	}{
		// TODO: Add test cases.
		{
			name: "test1",
			cap:  10,
			add:  []T{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
			want: []T{11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s heap.TopK[T]
			s.Init(10, func(a, b T) bool {
				return a < b
			})
			for _, v := range tt.add {
				s.Push(v)
			}
			i := 0
			for {
				if s.Empty() {
					break
				}
				v, ok := s.Pop()
				if !ok {
					break
				}
				if v != tt.want[i] {
					t.Errorf("TopK.Pop() = %v, want %v", v, tt.want[0])
				}
				i++
			}
		})
	}
}

func TestLowK_Push(t *testing.T) {
	type T = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cap  int
		add  []T
		want []T
	}{
		// TODO: Add test cases.
		{
			name: "test1",
			cap:  10,
			add:  []T{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
			want: []T{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var s heap.TopK[T]
			s.Init(10, func(a, b T) bool {
				return a > b
			})
			for _, v := range tt.add {
				s.Push(v)
			}
			i := 0
			for {
				if s.Empty() {
					break
				}
				v, ok := s.Pop()
				if !ok {
					break
				}
				if v != tt.want[i] {
					t.Errorf("TopK.Pop() = %v, want %v", v, tt.want[0])
				}
				i++
			}
		})
	}
}

func TestTopK_Pop(t *testing.T) {
	var math heap.TopK[*User]
	math.Init(3, func(a, b *User) bool {
		return a.scop < b.scop
	})

	// Push
	math.Push(&User{"1", 1})
	math.Push(&User{"2", 2})
	math.Push(&User{"3", 3})
	math.Push(&User{"4", 4})
	math.Push(&User{"5", 5})

	// Pop
	for math.Len() > 0 {
		fmt.Println(math.Pop())
	}
	// output:
	// 	3,4,5
}

type User struct {
	name string
	scop int
}

func TestTopK_BatchPush(t *testing.T) {
	type T = int
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		cap   int
		vals  []T
		want  int
		want2 []T
	}{
		// TODO: Add test cases.
		{
			name:  "test1",
			cap:   10,
			vals:  []T{20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
			want:  10,
			want2: []T{11, 12, 13, 14, 15, 16, 17, 18, 19, 20},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var h heap.TopK[T]
			h.Init(tt.cap, func(a, b T) bool {
				return a < b
			})
			got := h.BatchPush(tt.vals...)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("BatchPush(got) = %v, want %v", got, tt.want)
			}
			slice := h.Slice()
			if len(slice) != len(tt.want2) {
				t.Errorf("BatchPush(slice) = %v, want %v", slice, tt.want2)
			}
			for i, v := range slice {
				if v != tt.want2[i] {
					t.Errorf("BatchPush(range) = %v, want %v", slice, tt.want2)
				}
			}
		})
	}
}
