---
tags:
  - golang
  - 语言基础
  - 泛型
  - Generics
aliases:
  - 泛型
  - Go 泛型
  - Go Generics
  - 类型参数
phase: 1
---

# 06 - 泛型 (Generics)

> **学习目标**：掌握 Go 1.18+ 引入的泛型系统，理解类型参数、约束、类型推断，以及泛型的实战应用模式。

> [!info] 🔗 关联知识
> - 类型系统基础 → [[01-类型系统与变量|基本类型]]
> - 接口作为约束 → [[05-Struct与方法|接口定义]]
> - 接口底层 → [[02-接口底层实现|iface/eface]]
> - Slice 泛型操作 → [[04-Slice与Map底层原理|Slice 操作]]
> - TS 泛型对比 → [[01-基础类型与接口|TS 泛型]]

---

## 一、泛型解决什么问题？

在泛型出现之前，Go 要写"通用"代码只有两个选择，都很痛苦：

```go
// 方案1：为每种类型写一遍（代码爆炸）
func MaxInt(a, b int) int { if a > b { return a }; return b }
func MaxFloat64(a, b float64) float64 { if a > b { return a }; return b }
func MaxString(a, b string) string { if a > b { return a }; return b }

// 方案2：用 interface{}（丢失类型安全）
func Max(a, b interface{}) interface{} {
    // 需要类型断言，运行时可能 panic
    // 完全失去了编译期检查的优势
}
```

**泛型的答案**：写一次，适用所有类型，且编译期类型安全。

```go
// 一个函数搞定所有可比较类型
func Max[T cmp.Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}

Max(1, 2)          // int → 2
Max(3.14, 2.71)    // float64 → 3.14
Max("abc", "xyz")  // string → "xyz"
```

---

## 二、类型参数 (Type Parameters)

### 2.1 函数泛型

```go
// [T any] 中：
// T     = 类型参数名（约定用大写单字母）
// any   = 约束（T 可以是任何类型）
func Print[T any](value T) {
    fmt.Println(value)
}

// 多个类型参数
func Map[T any, U any](slice []T, fn func(T) U) []U {
    result := make([]U, len(slice))
    for i, v := range slice {
        result[i] = fn(v)
    }
    return result
}

// 使用
names := Map([]int{1, 2, 3}, func(n int) string {
    return fmt.Sprintf("item_%d", n)
})
// ["item_1", "item_2", "item_3"]
```

### 2.2 结构体泛型

```go
// 泛型栈
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func (s *Stack[T]) Len() int {
    return len(s.items)
}

// 使用
intStack := &Stack[int]{}
intStack.Push(1)
intStack.Push(2)
val, _ := intStack.Pop() // 2

strStack := &Stack[string]{}
strStack.Push("hello")
```

### 2.3 接口泛型

```go
// 泛型仓储接口（Repository 模式）
type Repository[T any, ID comparable] interface {
    FindByID(id ID) (T, error)
    FindAll() ([]T, error)
    Create(entity T) error
    Update(entity T) error
    Delete(id ID) error
}

// 具体实现
type UserRepo struct {
    db *sql.DB
}

// UserRepo 实现 Repository[User, int]
func (r *UserRepo) FindByID(id int) (User, error) { /* ... */ }
```

---

## 三、约束 (Constraints)

约束定义了类型参数必须满足的能力。**约束本质上就是接口**。

### 3.1 内置约束

```go
import (
    "cmp"
    "constraints"  // golang.org/x/exp/constraints（部分已入标准库）
)

// any        → 无限制，任何类型都行
// comparable → 支持 == 和 != 运算（可作为 map 的 key）
// cmp.Ordered → 支持 < <= >= > 运算（数字和字符串）
```

### 3.2 自定义约束

```go
// 用接口定义约束
type Number interface {
    int | int8 | int16 | int32 | int64 |
    float32 | float64
}

func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}

Sum([]int{1, 2, 3})           // 6
Sum([]float64{1.1, 2.2, 3.3}) // 6.6

// 带波浪号 ~ ：包含底层类型（支持自定义类型）
type Integer interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64
}

type UserID int  // 底层类型是 int
// 有了 ~int，UserID 也能满足 Integer 约束
```

### 3.3 方法约束

```go
// 约束可以像普通接口一样要求方法
type Stringer interface {
    String() string
}

func PrintAll[T Stringer](items []T) {
    for _, item := range items {
        fmt.Println(item.String())
    }
}

// 混合约束：类型集合 + 方法
type StringableNumber interface {
    ~int | ~float64
    String() string
}
```

---

## 四、类型推断 (Type Inference)

大多数情况下，编译器可以自动推断类型参数，不需要显式写出来：

```go
func Min[T cmp.Ordered](a, b T) T {
    if a < b { return a }
    return b
}

// 显式指定（可以但不必要）
result := Min[int](3, 5)

// 类型推断（编译器从实参推断 T = int）
result := Min(3, 5)    // ✅ 推荐写法

// 但有时候推断失败，必须显式指定
result := Map[int, string](nums, toString)
```

---

## 五、标准库泛型工具（Go 1.21+）

### 5.1 slices 包

```go
import "slices"

// 排序
nums := []int{3, 1, 4, 1, 5}
slices.Sort(nums)                // [1, 1, 3, 4, 5]
slices.SortFunc(nums, func(a, b int) int {
    return b - a                 // 降序
})

// 查找
idx, found := slices.BinarySearch(nums, 3)

// 判断
slices.Contains(nums, 4)        // true
slices.Equal(a, b)              // 两个 slice 是否相等

// 操作
slices.Reverse(nums)
slices.Compact(nums)            // 去除连续重复
cloned := slices.Clone(nums)
```

### 5.2 maps 包

```go
import "maps"

m := map[string]int{"a": 1, "b": 2}

keys := maps.Keys(m)            // 所有 key
values := maps.Values(m)        // 所有 value
cloned := maps.Clone(m)         // 浅拷贝
maps.Equal(m1, m2)              // 是否相等
maps.DeleteFunc(m, func(k string, v int) bool {
    return v < 2                 // 删除 value < 2 的
})
```

---

## 六、泛型实战模式

### 6.1 泛型 Result 类型（模拟 Rust 风格）

```go
type Result[T any] struct {
    Value T
    Err   error
}

func Ok[T any](value T) Result[T] {
    return Result[T]{Value: value}
}

func Fail[T any](err error) Result[T] {
    return Result[T]{Err: err}
}

func (r Result[T]) Unwrap() (T, error) {
    return r.Value, r.Err
}
```

### 6.2 泛型 Set

```go
type Set[T comparable] struct {
    items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
    return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(item T)          { s.items[item] = struct{}{} }
func (s *Set[T]) Remove(item T)       { delete(s.items, item) }
func (s *Set[T]) Contains(item T) bool { _, ok := s.items[item]; return ok }
func (s *Set[T]) Len() int            { return len(s.items) }
```

### 6.3 泛型 API 响应封装

```go
type ApiResponse[T any] struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Data    T      `json:"data"`
}

func Success[T any](data T) ApiResponse[T] {
    return ApiResponse[T]{Code: 200, Message: "ok", Data: data}
}

func Error[T any](code int, msg string) ApiResponse[T] {
    return ApiResponse[T]{Code: code, Message: msg}
}
```

---

## 七、泛型的限制与注意事项

```go
// 1. 方法不能有自己的类型参数（只能用结构体的）
type Box[T any] struct { value T }
// func (b *Box[T]) Convert[U any]() U { ... }  // ❌ 编译错误
// 解决：改成普通函数
func Convert[T any, U any](b *Box[T], fn func(T) U) U { return fn(b.value) }

// 2. 不能用于运算符重载
// Go 没有运算符重载，泛型也无法改变这一点

// 3. 不要过度使用泛型
// ✅ 适合：数据结构、集合操作、工具函数
// ❌ 不适合：业务逻辑（用接口多态更清晰）
```

> **Go 泛型哲学**：用泛型来操作**数据结构和容器**，用接口来描述**行为和抽象**。

---

## 八、关键要点总结

| 要点 | 描述 |
|------|------|
| `[T any]` | 类型参数声明 |
| 约束 | 接口作为类型约束（any, comparable, cmp.Ordered） |
| `~int` | 波浪号包含底层类型为 int 的所有自定义类型 |
| 类型推断 | 编译器通常能自动推断类型参数 |
| slices/maps 包 | Go 1.21+ 标准库泛型工具 |
| 不要过度使用 | 数据结构和工具函数 → 泛型；行为抽象 → 接口 |

---

## 导航

⬅️ 上一篇 [[05-Struct与方法]] ｜ ➡️ 下一篇 [[07-单元测试与Benchmark]] ｜ 🏠 [[Golang README|Go 学习路线图]]
