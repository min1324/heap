package heap_test

import (
	"fmt"
	"heap"
	"testing"
)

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
