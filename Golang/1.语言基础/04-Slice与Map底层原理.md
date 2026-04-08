---
tags:
  - golang
  - 语言基础
  - slice
  - map
  - 底层原理
aliases:
  - Slice与Map底层原理
  - Go Slice
  - Go Map
  - Go 切片
phase: 1
---

# 04 - Slice 与 Map 底层原理

> **学习目标**：深入理解 slice 和 map 的内存布局与底层实现，掌握性能优化技巧，避免常见陛阱。

> [!info] 🔗 关联知识
> - 类型基础 → [[01-类型系统与变量|复合类型]]
> - 并发安全 Map → [[03-sync包详解|sync.Map]]
> - 内存管理 → [[01-内存管理与GC|GC 与内存泄漏]]
> - 性能优化 → [[05-性能优化与Profiling]]
> - for range → [[02-控制流与函数|for range 陛阱]]

---

## 一、数组（Array）— 理解 Slice 的前提

### 1.1 数组基础

```go
// 数组是固定长度的值类型
var arr [5]int                    // [0, 0, 0, 0, 0]
arr2 := [3]string{"a", "b", "c"}
arr3 := [...]int{1, 2, 3, 4}     // 编译器推断长度为 4

// 长度是类型的一部分
var a [3]int
var b [4]int
// a = b  // ❌ 编译错误：[3]int 和 [4]int 是不同类型

// 数组是值类型，赋值/传参会复制所有元素
func modify(arr [3]int) {
    arr[0] = 999  // 修改的是副本，不影响原数组
}
```

> 💡 在 Go 中，数组很少直接使用，几乎总是用 slice 来替代。

---

## 二、Slice 底层原理

### 2.1 Slice 内部结构

```go
// runtime/slice.go 中的定义
type slice struct {
    array unsafe.Pointer  // 指向底层数组的指针
    len   int             // 当前长度（已使用的元素个数）
    cap   int             // 容量（底层数组的总长度）
}
```

**内存布局图解**：

```
slice header (24 bytes on 64-bit)
┌──────────┬──────┬──────┐
│  array   │ len  │ cap  │
│ (8 bytes)│(8 B) │(8 B) │
└─────┬────┴──────┴──────┘
      │
      ▼
┌───┬───┬───┬───┬───┬───┬───┐
│ 1 │ 2 │ 3 │ 4 │ 5 │   │   │   ← 底层数组
└───┴───┴───┴───┴───┴───┴───┘
  0   1   2   3   4   5   6
                  ↑           ↑
                 len=5       cap=7
```

```go
s := make([]int, 5, 7)
fmt.Println(len(s))  // 5
fmt.Println(cap(s))  // 7
```

### 2.2 Slice 创建方式

```go
// 方式1：从数组创建（切片操作）
arr := [5]int{10, 20, 30, 40, 50}
s1 := arr[1:3]   // [20, 30]，len=2, cap=4
// s1 和 arr 共享底层数组！

// 方式2：字面量
s2 := []int{1, 2, 3}  // len=3, cap=3

// 方式3：make
s3 := make([]int, 5)      // len=5, cap=5，元素全为 0
s4 := make([]int, 0, 10)  // len=0, cap=10

// 方式4：nil slice vs 空 slice
var s5 []int            // nil slice: array=nil, len=0, cap=0
s6 := []int{}           // 空 slice: array=非nil, len=0, cap=0
s7 := make([]int, 0)    // 空 slice: array=非nil, len=0, cap=0

// 它们的区别：
fmt.Println(s5 == nil)  // true
fmt.Println(s6 == nil)  // false
// JSON 序列化：nil → null, 空 → []
```

### 2.3 切片操作与共享底层数组

```go
original := []int{1, 2, 3, 4, 5}
sub := original[1:3]  // [2, 3]

// ⚠️ sub 和 original 共享底层数组
sub[0] = 999
fmt.Println(original)  // [1, 999, 3, 4, 5]  ← 原始 slice 也被修改了！

// 完整的切片表达式：s[low:high:max]
// max 限制新 slice 的 capacity
safe := original[1:3:3]  // len=2, cap=2（而不是 cap=4）
// 这样 append 到 safe 时会创建新的底层数组，不会影响 original
```

### 2.4 append 与扩容机制

```go
s := make([]int, 0, 4)

// append 在 cap 够用时，不会分配新数组
s = append(s, 1, 2, 3, 4)  // len=4, cap=4，使用原数组

// append 在 cap 不够时，分配新数组并复制
s = append(s, 5)  // len=5, cap=8 ← 扩容了！
```

**Go 1.18+ 的扩容策略**：

```go
// 简化版扩容逻辑 (runtime/slice.go growslice)
func growslice(oldCap, newCap int) int {
    if newCap > 2*oldCap {
        return newCap
    }
    if oldCap < 256 {
        return 2 * oldCap  // 小 slice 翻倍
    }
    // 大 slice：增长 25% + 一些缓冲
    newcap := oldCap
    for newcap < newCap {
        newcap += (newcap + 3*256) / 4
    }
    return newcap
}
```

**扩容观察实验**：

```go
s := make([]int, 0)
prevCap := 0
for i := 0; i < 20; i++ {
    s = append(s, i)
    if cap(s) != prevCap {
        fmt.Printf("len=%2d, cap=%2d (grew from %d)\n", len(s), cap(s), prevCap)
        prevCap = cap(s)
    }
}
// 输出示例：
// len= 1, cap= 1 (grew from 0)
// len= 2, cap= 2 (grew from 1)
// len= 3, cap= 4 (grew from 2)
// len= 5, cap= 8 (grew from 4)
// len= 9, cap=16 (grew from 8)
```

### 2.5 Slice 常见陷阱

```go
// 陷阱1：append 可能返回新 slice
s1 := []int{1, 2, 3}
s2 := s1
s1 = append(s1, 4)  // 如果触发扩容，s1 和 s2 指向不同数组
// 总是使用 s = append(s, ...) 的形式！

// 陷阱2：内存泄漏 — 大数组上的小 slice
func getFirst10(data []byte) []byte {
    return data[:10]  // ❌ 底层数组不会被 GC（即使只用了 10 字节）
}

func getFirst10Safe(data []byte) []byte {
    result := make([]byte, 10)
    copy(result, data[:10])
    return result  // ✅ 新的底层数组，旧数组可以被 GC
}

// 陷阱3：并发不安全
// slice 不是线程安全的，并发读写需要加锁
```

### 2.6 Slice 操作备忘录

```go
// 复制 slice
dst := make([]int, len(src))
copy(dst, src)
// 或 Go 1.21+
dst := slices.Clone(src)

// 删除元素（保持顺序）
s = append(s[:i], s[i+1:]...)

// 删除元素（不保持顺序，更高效）
s[i] = s[len(s)-1]
s = s[:len(s)-1]

// 在位置 i 插入元素
s = append(s[:i], append([]T{elem}, s[i:]...)...)
// 或更高效的方式
s = append(s, zero)
copy(s[i+1:], s[i:])
s[i] = elem

// 过滤（原地，不分配新内存）
n := 0
for _, v := range s {
    if keep(v) {
        s[n] = v
        n++
    }
}
s = s[:n]
```

---

## 三、Map 底层原理

### 3.1 Map 基础

```go
// 创建
m := make(map[string]int)
m := map[string]int{
    "alice": 90,
    "bob":   85,
}

// CRUD 操作
m["charlie"] = 95                // 增/改
score := m["alice"]              // 查（不存在返回零值）
score, ok := m["david"]         // 查（带存在性检查）
delete(m, "bob")                // 删
```

### 3.2 Map 内部结构概览

```go
// runtime/map.go 中的核心结构
type hmap struct {
    count     int            // 元素个数（len() 返回值）
    flags     uint8          // 状态标志（是否正在写入等）
    B         uint8          // 桶的数量 = 2^B
    noverflow uint16         // 溢出桶的近似数量
    hash0     uint32         // 哈希种子（随机化）
    buckets   unsafe.Pointer // 桶数组的指针
    oldbuckets unsafe.Pointer // 扩容时的旧桶
    nevacuate  uintptr       // 扩容进度
    extra *mapextra          // 溢出桶等额外信息
}
```

**桶（bucket）结构**：

```
每个 bucket 最多存储 8 个 key-value 对
┌────────────────────────────────────────────────┐
│ tophash [8]uint8  — 每个 key 哈希值的高 8 位    │
├────────────────────────────────────────────────┤
│ keys    [8]keyType                              │
├────────────────────────────────────────────────┤
│ values  [8]valueType                            │
├────────────────────────────────────────────────┤
│ overflow *bucket  — 链接到溢出桶                 │
└────────────────────────────────────────────────┘
```

> 💡 **设计巧妙之处**：keys 和 values 分别连续存储（而非交替），减少了内存对齐带来的 padding 浪费。

### 3.3 哈希查找过程

```
查找 key = "alice"

1. 计算哈希值 h = hash("alice")
2. 取低 B 位确定桶编号：bucket_idx = h & (2^B - 1)
3. 取高 8 位作为 tophash：top = h >> (64 - 8)
4. 在桶中遍历 tophash[0..7]，快速比较
5. tophash 匹配后，再比较完整的 key
6. 如果当前桶没找到，沿 overflow 链继续找
```

### 3.4 Map 扩容机制

| 条件 | 扩容方式 | 说明 |
|------|----------|------|
| `count / 2^B > 6.5`（负载因子过高） | 双倍扩容 | 桶数量翻倍，重新分配 |
| 溢出桶过多但负载因子不高 | 等量扩容 | 桶数量不变，重新整理 |

**渐进式迁移（Incremental Evacuation）**：
- 不是一次性迁移所有数据（避免卡顿）
- 每次操作（插入/删除/查找）时迁移 1-2 个旧桶
- 通过 `oldbuckets` 和 `nevacuate` 追踪迁移进度

### 3.5 Map 遍历顺序随机化

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

// 每次运行，遍历顺序可能不同
for k, v := range m {
    fmt.Println(k, v)
}
// Go 故意在 range map 时引入随机起始位置
// 目的：防止开发者依赖遍历顺序
```

**需要有序遍历时**：

```go
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}
sort.Strings(keys)
for _, k := range keys {
    fmt.Println(k, m[k])
}
```

### 3.6 Map 注意事项

```go
// 1. Map 是引用类型（传参不会复制数据）
func modify(m map[string]int) {
    m["new"] = 100  // 会修改原 map
}

// 2. nil map 可读不可写
var m map[string]int  // nil
_ = m["key"]          // ✅ 返回零值
// m["key"] = 1       // ❌ panic: assignment to entry in nil map

// 3. Map 不是并发安全的
// 并发读写 panic: concurrent map read and map write
// 解决方案A：sync.RWMutex
// 解决方案B：sync.Map（适合读多写少场景）

// 4. Map 的 value 不可寻址
m := map[string]Point{"a": {1, 2}}
// m["a"].X = 10  // ❌ 编译错误：cannot assign to struct field in map

// 解决方案：用指针
m := map[string]*Point{"a": {1, 2}}
m["a"].X = 10  // ✅

// 或取出修改后放回
p := m["a"]
p.X = 10
m["a"] = p
```

---

## 四、sync.Map

```go
// sync.Map 适用于以下场景：
// 1. 读多写少
// 2. 多个 goroutine 读写不同的 key

var sm sync.Map

// 存储
sm.Store("key", "value")

// 加载
value, ok := sm.Load("key")

// 存在则加载，不存在则存储
actual, loaded := sm.LoadOrStore("key", "default")

// 删除
sm.Delete("key")

// 遍历
sm.Range(func(key, value interface{}) bool {
    fmt.Println(key, value)
    return true  // 返回 false 停止遍历
})
```

---

## 五、性能优化建议

### Slice 优化

```go
// 1. 预分配容量（避免频繁扩容）
// ❌
var s []int
for i := 0; i < 10000; i++ {
    s = append(s, i)  // 多次扩容 + 复制
}

// ✅
s := make([]int, 0, 10000)
for i := 0; i < 10000; i++ {
    s = append(s, i)  // 不会触发扩容
}

// 2. 避免大 slice 上的小子切片导致内存泄漏
// 3. copy 比 append 重新切片更明确
```

### Map 优化

```go
// 1. 预分配大小
m := make(map[string]int, 10000)  // 预分配减少扩容次数

// 2. 小 map 可以考虑用 slice（缓存友好）
// 当元素 < 20 个时，遍历 slice 可能比 map 查找更快

// 3. string key 可以考虑 intern（复用字符串减少内存）
```

---

## 六、思考与练习

### 🤔 思考题

1. 为什么 slice 的 `append` 函数需要返回新的 slice？能否设计成不需要返回值的形式？
2. 为什么 Go 不允许对 map 中的 struct value 直接取地址？
3. `sync.Map` 和 `map + sync.RWMutex` 各自适合什么场景？

### 💻 编码练习

```go
// 练习1：实现一个动态数组（不使用内置 slice）
// 底层用 array + len + cap，手动实现 Append/Get/Set/Delete

// 练习2：用 slice 实现一个栈（Stack）和队列（Queue）
// Stack: Push, Pop, Peek, Len
// Queue: Enqueue, Dequeue, Peek, Len

// 练习3：实现一个简单的 LRU 缓存
// 用 map + 双向链表实现
// 支持 Get(key), Put(key, value)，容量满时淘汰最久未使用的

// 练习4：写一个程序观察 slice 扩容行为
// 记录每次 cap 变化时的 len, cap, 底层数组地址
```

---

## 七、关键要点总结

| 要点 | Slice | Map |
|------|-------|-----|
| 底层结构 | `(ptr, len, cap)` | `hmap + bucket` |
| 零值 | `nil`，可读不可写(仅 append) | `nil`，可读不可写 |
| 引用语义 | 共享底层数组 | 始终是引用 |
| 并发安全 | ❌ | ❌ |
| 扩容策略 | 2x (小) → 1.25x (大) | 负载因子 > 6.5 或溢出桶过多 |
| 关键优化 | 预分配 cap | 预分配 hint |

---

---

## 导航

⬅️ 上一篇 [[03-错误处理]] ｜ ➡️ 下一篇 [[05-Struct与方法]] ｜ 🏠 [[Golang README|Go 学习路线图]]

