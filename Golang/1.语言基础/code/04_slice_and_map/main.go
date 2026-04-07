// Package main 演示 Slice 与 Map 的底层原理与常见操作
package main

import (
	"fmt"
	"sort"
	"unsafe"
)

// ============================================================
// 练习1：观察 Slice 扩容行为
// ============================================================

func observeSliceGrowth() {
	fmt.Println("=== Slice 扩容行为观察 ===")
	fmt.Printf("%-5s %-5s %-18s\n", "Len", "Cap", "Array Pointer")
	fmt.Println("---   ---   ------------------")

	var s []int
	prevCap := cap(s)
	prevPtr := fmt.Sprintf("%p", s)

	for i := 0; i < 30; i++ {
		s = append(s, i)
		ptr := fmt.Sprintf("%p", s)
		if cap(s) != prevCap {
			fmt.Printf("%-5d %-5d %-18s (cap: %d → %d, 地址变了: %v)\n",
				len(s), cap(s), ptr, prevCap, cap(s), ptr != prevPtr)
			prevCap = cap(s)
			prevPtr = ptr
		}
	}
}

// ============================================================
// 练习2：Slice 与底层数组共享实验
// ============================================================

func sliceSharingExperiment() {
	fmt.Println("\n=== Slice 底层数组共享实验 ===")

	// 实验1：切片共享原始数组
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3] // [2, 3]
	fmt.Printf("修改前: original=%v, sub=%v\n", original, sub)

	sub[0] = 999
	fmt.Printf("修改后: original=%v, sub=%v\n", original, sub)
	fmt.Println("→ 子切片修改影响了原始切片！")

	// 实验2：使用三索引切片避免共享
	original2 := []int{1, 2, 3, 4, 5}
	safe := original2[1:3:3] // len=2, cap=2
	fmt.Printf("\n三索引切片: safe=%v, len=%d, cap=%d\n", safe, len(safe), cap(safe))

	safe = append(safe, 99)
	fmt.Printf("append 后: original2=%v, safe=%v\n", original2, safe)
	fmt.Println("→ 三索引切片 append 不影响原始切片！")

	// 实验3：copy 创建独立副本
	original3 := []int{1, 2, 3, 4, 5}
	copied := make([]int, len(original3))
	copy(copied, original3)
	copied[0] = 999
	fmt.Printf("\ncopy 副本: original3=%v, copied=%v\n", original3, copied)
	fmt.Println("→ copy 创建了完全独立的副本！")
}

// ============================================================
// 练习3：自定义动态数组
// ============================================================

// DynamicArray 不使用内置 slice 的动态数组实现
type DynamicArray struct {
	data *[1024]int // 简化：使用固定大小底层数组
	len  int
	cap  int
}

func NewDynamicArray(capacity int) *DynamicArray {
	if capacity > 1024 {
		capacity = 1024
	}
	return &DynamicArray{
		data: new([1024]int),
		len:  0,
		cap:  capacity,
	}
}

func (da *DynamicArray) Append(val int) {
	if da.len >= da.cap {
		// 扩容（简化版：翻倍，但不超过 1024）
		newCap := da.cap * 2
		if newCap > 1024 {
			newCap = 1024
		}
		if da.len >= newCap {
			panic("dynamic array overflow")
		}
		da.cap = newCap
	}
	da.data[da.len] = val
	da.len++
}

func (da *DynamicArray) Get(index int) int {
	if index < 0 || index >= da.len {
		panic(fmt.Sprintf("index out of range: %d (len=%d)", index, da.len))
	}
	return da.data[index]
}

func (da *DynamicArray) Len() int { return da.len }
func (da *DynamicArray) Cap() int { return da.cap }

func (da *DynamicArray) String() string {
	s := "["
	for i := 0; i < da.len; i++ {
		if i > 0 {
			s += ", "
		}
		s += fmt.Sprintf("%d", da.data[i])
	}
	s += "]"
	return s
}

func demoDynamicArray() {
	fmt.Println("\n=== 自定义动态数组 ===")
	da := NewDynamicArray(4)
	for i := 1; i <= 10; i++ {
		da.Append(i * 10)
		fmt.Printf("Append(%d): len=%d, cap=%d, data=%s\n", i*10, da.Len(), da.Cap(), da)
	}
}

// ============================================================
// 练习4：用 Slice 实现 Stack 和 Queue
// ============================================================

// Stack 栈（后进先出）
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T)    { s.items = append(s.items, item) }
func (s *Stack[T]) Len() int      { return len(s.items) }
func (s *Stack[T]) IsEmpty() bool { return len(s.items) == 0 }

func (s *Stack[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if s.IsEmpty() {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Queue 队列（先进先出）
type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(item T) { q.items = append(q.items, item) }
func (q *Queue[T]) Len() int       { return len(q.items) }
func (q *Queue[T]) IsEmpty() bool  { return len(q.items) == 0 }

func (q *Queue[T]) Dequeue() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

func demoStackAndQueue() {
	fmt.Println("\n=== Stack 栈 ===")
	stack := &Stack[string]{}
	stack.Push("first")
	stack.Push("second")
	stack.Push("third")

	for !stack.IsEmpty() {
		item, _ := stack.Pop()
		fmt.Printf("Pop: %s\n", item)
	}

	fmt.Println("\n=== Queue 队列 ===")
	queue := &Queue[int]{}
	queue.Enqueue(1)
	queue.Enqueue(2)
	queue.Enqueue(3)

	for !queue.IsEmpty() {
		item, _ := queue.Dequeue()
		fmt.Printf("Dequeue: %d\n", item)
	}
}

// ============================================================
// 练习5：Map 操作与注意事项
// ============================================================

func demoMapOperations() {
	fmt.Println("\n=== Map 操作演示 ===")

	// 创建与操作
	scores := map[string]int{
		"Alice":   95,
		"Bob":     87,
		"Charlie": 92,
		"Diana":   78,
		"Eve":     99,
	}

	// 遍历（顺序不确定）
	fmt.Println("--- 无序遍历 ---")
	for name, score := range scores {
		fmt.Printf("%s: %d\n", name, score)
	}

	// 有序遍历
	fmt.Println("\n--- 有序遍历（按名字排序）---")
	names := make([]string, 0, len(scores))
	for name := range scores {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Printf("%s: %d\n", name, scores[name])
	}

	// 检查 key 是否存在
	fmt.Println("\n--- 检查 key 是否存在 ---")
	if score, ok := scores["Frank"]; ok {
		fmt.Printf("Frank: %d\n", score)
	} else {
		fmt.Println("Frank 不存在")
	}

	// nil vs 空 map
	fmt.Println("\n--- nil vs 空 map ---")
	var nilMap map[string]int
	emptyMap := map[string]int{}
	fmt.Printf("nil map == nil: %v, len=%d\n", nilMap == nil, len(nilMap))
	fmt.Printf("empty map == nil: %v, len=%d\n", emptyMap == nil, len(emptyMap))

	// slice header 大小
	fmt.Printf("\n--- 数据结构大小 ---\n")
	fmt.Printf("slice header: %d bytes\n", unsafe.Sizeof([]int{}))
	fmt.Printf("map (hmap ptr): %d bytes\n", unsafe.Sizeof(map[string]int{}))
	fmt.Printf("string header: %d bytes\n", unsafe.Sizeof(""))
}

// ============================================================
// 额外：Slice 操作备忘录实践
// ============================================================

func demoSliceOperations() {
	fmt.Println("\n=== Slice 操作备忘录 ===")

	// 删除元素（保持顺序）
	s := []int{1, 2, 3, 4, 5}
	i := 2 // 删除索引 2 的元素 (3)
	s = append(s[:i], s[i+1:]...)
	fmt.Printf("删除索引 2 (保序): %v\n", s)

	// 删除元素（不保持顺序，高效）
	s2 := []int{1, 2, 3, 4, 5}
	i = 1 // 删除索引 1 的元素 (2)
	s2[i] = s2[len(s2)-1]
	s2 = s2[:len(s2)-1]
	fmt.Printf("删除索引 1 (不保序): %v\n", s2)

	// 原地过滤
	s3 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	n := 0
	for _, v := range s3 {
		if v%2 == 0 { // 只保留偶数
			s3[n] = v
			n++
		}
	}
	s3 = s3[:n]
	fmt.Printf("原地过滤偶数: %v\n", s3)
}

// ============================================================
// main
// ============================================================

func main() {
	observeSliceGrowth()
	sliceSharingExperiment()
	demoDynamicArray()
	demoStackAndQueue()
	demoMapOperations()
	demoSliceOperations()
}
