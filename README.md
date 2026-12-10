# Heap

`heap` 是一个基于 Go 1.18+ 泛型实现的线程安全堆数据结构。它通过封装互斥锁（`sync.Mutex`）和原子操作（`sync/atomic`）提供了并发安全保证，并支持自定义比较函数，从而可以灵活地用作最小堆或最大堆。

## 特性

- **泛型支持**：支持任意可比较的数据类型 `T`。
- **线程安全**：所有读写操作均内置锁机制，可安全地在多个 goroutine 中并发使用。
- **自定义排序**：通过传入比较函数 `func(a, b T) bool` 自由定义最小堆或最大堆。
- **容量限制**：支持初始化时设定容量上限，防止无限制的内存增长。
- **丰富的 API**：提供 `Push`, `Pop`, `Top`, `Remove`, `Clone`, `Slice` 等便捷方法。

## 快速开始

### 1. 导入包

假设您的模块名为 `github.com/yourusername/heap`：

```go
import "github.com/yourusername/heap"
```

### 2. 创建并使用最大堆/最小堆

以下示例展示了如何创建一个整型的**最大堆**，并进行基本的压入和弹出操作：

```go
package main

import (
	"fmt"
	// "github.com/yourusername/heap" // 替换为实际的模块路径
)

func main() {
	// 定义比较函数：如果 a > b 返回 true，则是最大堆
	maxHeapFunc := func(a, b int) bool {
		return a > b
	}

	// 创建一个容量为 10 的整型最大堆
	h := heap.NewType[int](10, maxHeapFunc)

	// 向堆中插入元素
	h.Push(10)
	h.Push(20)
	h.Push(5)

	// 查看堆顶元素
	if val, ok := h.Top(); ok {
		fmt.Printf("堆顶元素: %d\n", val) // 输出: 堆顶元素: 20
	}

	// 弹出元素（按从大到小的顺序弹出）
	for !h.Empty() {
		val, _ := h.Pop()
		fmt.Printf("弹出: %d\n", val)
	}
	// 堆顶元素: 20
	// 弹出: 20
	// 弹出: 10
	// 弹出: 5
	hu64 := heap.NewType(10, func(a, b string) bool {
		return a < b
	})
	hu64.Push("hello ")
	hu64.Push("world ")
	for !hu64.Empty() {
		val, _ := hu64.Pop()
		fmt.Printf("弹出: %s\n", val)
	}
	// 弹出: hello
	// 弹出: world
}

```

## API 文档

### `NewType[T any](cap int,f func(a,b T) bool) *Type[T]`

创建并初始化一个新的堆实例。

* `cap`: 堆的初始容量。如果小于 1 或大于 `MaxCap`，则默认设为 0（表示动态扩容直到达到 `MaxCap`）。
* `f`: 元素的比较函数。若 `a < b` 返回 `true` 则为最小堆；若 `a > b` 返回 `true` 则为最大堆。

### `Init(cap int, f func(a, b T) bool)`

初始化堆。如果堆已经被初始化过，则此操作会被忽略。如果传入的 `f` 为 `nil`，将会触发 `panic`。

### `Len() int`

返回当前堆中的元素数量。

### `Cap() int`

返回当前堆的容量限制。

### `Empty() bool`

判断堆是否为空。

### `Full() bool`

判断堆是否已满。如果容量限制为 0，则当长度达到 `MaxCap` 时返回 `true`。

### `Push(x T) bool`

向堆中插入元素 `x`。如果堆已满则返回 `false`，插入成功返回 `true`。

### `Pop() (val T, ok bool)`

弹出并返回堆顶元素。如果堆为空，则返回零值和 `false`。

### `Top() (val T, ok bool)`

返回堆顶元素但不移除它。如果堆为空，则返回零值和 `false`。

### `Remove(i int) (val T, loaded bool)`

删除并返回堆中索引为 `i` 的元素。如果索引越界，则返回零值和 `false`。

### `Clone() *Type[T]`

创建并返回当前堆的一个深拷贝副本。

### `Slice() []T`

将堆中的所有元素以切片的形式返回（通常返回的是按堆的排序规则排好序的切片）。此操作不影响原堆。

## 注意事项

1. **并发安全**：虽然该实现是线程安全的，但在高并发场景下，多个操作组合使用时（如先 `Top` 再 `Pop`）仍需注意竞态条件，因为这两次调用之间锁会被释放。
2. **内存泄漏预防**：在底层的 `Pop` 实现中，已经对弹出的数组索引位置进行了零值处理（`e.data[n] = zero`），以避免因引用残留导致的内存泄漏。
3. **MaxCap**：代码中引用了常量 `MaxCap`，请确保在实际使用前在包内定义该常量（例如：`const MaxCap = 1<<32 - 1`）。
