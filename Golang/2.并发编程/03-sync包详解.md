---
tags:
  - golang
  - 并发编程
  - sync
  - mutex
  - atomic
  - 原子操作
aliases:
  - sync包详解
  - Go sync
  - Go Mutex
  - Go WaitGroup
  - Go atomic
phase: 2
---

# 03 - sync 包详解

> **学习目标**：掌握 sync 包中所有同步原语的使用场景、底层原理和最佳实践。

> [!info] 🔗 关联知识
> - Goroutine → [[01-Goroutine调度模型(GMP)]]
> - Channel 替代 → [[02-Channel原理与模式|Channel vs Mutex]]
> - 零值可用 → [[01-类型系统与变量|零值机制]]
> - 并发 Map → [[04-Slice与Map底层原理|Map 底层]]
> - Pool 与 GC → [[01-内存管理与GC]]
> - errgroup → [[05-并发设计模式]]

---

## 一、sync.Mutex — 互斥锁

### 1.1 基本用法

```go
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.count
}
```

### 1.2 Mutex 的两种模式

```
正常模式 (Normal Mode):
- 等待者按 FIFO 排队
- 但被唤醒的 goroutine 要和新到的 goroutine 竞争锁
- 新 goroutine 有优势（已在 CPU 上运行）

饥饿模式 (Starvation Mode):
- 当等待时间超过 1ms 时切换到饥饿模式
- 锁直接交给队首等待者，新到的 goroutine 不参与竞争
- 保证公平性，避免尾延迟过大
```

### 1.3 注意事项

```go
// ❌ 不要复制 Mutex（包含状态）
type Bad struct {
    mu sync.Mutex
}
b1 := Bad{}
b2 := b1  // ❌ 复制了 Mutex 的状态

// ❌ 不要重复解锁
mu.Lock()
mu.Unlock()
mu.Unlock()  // ❌ panic: sync: unlock of unlocked mutex

// ❌ 不要递归加锁（Go 的 Mutex 不支持重入）
mu.Lock()
mu.Lock()  // ❌ 死锁！

// ✅ 零值可用
var mu sync.Mutex  // 无需初始化
mu.Lock()
```

---

## 二、sync.RWMutex — 读写锁

### 2.1 读写锁规则

```
├── 读锁（RLock）：
│   ├── 多个读者可以同时持有读锁
│   └── 有读锁时，写锁阻塞
│
└── 写锁（Lock）：
    ├── 同一时间只能有一个写者持有写锁
    └── 有写锁时，读锁和写锁都阻塞
```

```go
type SafeMap struct {
    mu sync.RWMutex
    m  map[string]int
}

// 读操作用 RLock（允许并发读）
func (sm *SafeMap) Get(key string) (int, bool) {
    sm.mu.RLock()
    defer sm.mu.RUnlock()
    val, ok := sm.m[key]
    return val, ok
}

// 写操作用 Lock（独占）
func (sm *SafeMap) Set(key string, value int) {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    sm.m[key] = value
}
```

### 2.2 适用场景

| 场景 | Mutex | RWMutex |
|------|-------|---------|
| 读多写少 | ❌ 读也互斥 | ✅ 读并发 |
| 写多读少 | ✅ 更简单 | ❌ 开销更大 |
| 读写均衡 | ✅ | 看情况 |

> 💡 **经验法则**：读写比大于 10:1 时考虑 RWMutex，否则用 Mutex 更简单。

---

## 三、sync.WaitGroup — 等待组

```go
func main() {
    var wg sync.WaitGroup

    urls := []string{
        "https://golang.org",
        "https://google.com",
        "https://github.com",
    }

    for _, url := range urls {
        wg.Add(1)  // 计数器+1（在 goroutine 外调用！）
        go func(u string) {
            defer wg.Done()  // 计数器-1
            resp, err := http.Get(u)
            if err != nil {
                log.Printf("Error: %v", err)
                return
            }
            defer resp.Body.Close()
            fmt.Printf("%s: %s\n", u, resp.Status)
        }(url)
    }

    wg.Wait()  // 阻塞直到计数器归零
    fmt.Println("All done!")
}
```

### 注意事项

```go
// ⚠️ Add 必须在 goroutine 外调用
// ❌ 错误
go func() {
    wg.Add(1)  // 可能在 Wait 之后才执行
    defer wg.Done()
}()
wg.Wait()

// ✅ 正确
wg.Add(1)
go func() {
    defer wg.Done()
}()
wg.Wait()

// ⚠️ 不要把 WaitGroup 当值传递
// ❌ func worker(wg sync.WaitGroup)   → 复制了 WaitGroup
// ✅ func worker(wg *sync.WaitGroup)  → 传递指针
```

---

## 四、sync.Once — 单次执行

### 4.1 基本用法

```go
var (
    instance *Database
    once     sync.Once
)

// GetDB 返回数据库单例
func GetDB() *Database {
    once.Do(func() {
        // 无论多少 goroutine 调用 GetDB，这里只执行一次
        instance = connectDB()
    })
    return instance
}
```

### 4.2 Once 的保证

```go
// 1. 函数只执行一次，即使并发调用
// 2. 所有调用者都会等待第一次执行完成后才返回
// 3. 如果 f panic 了，Once 仍然认为已执行（后续调用不会重试）

// Go 1.21+ sync.OnceFunc / sync.OnceValue
cleanup := sync.OnceFunc(func() {
    fmt.Println("清理资源（只执行一次）")
})
cleanup()  // 执行
cleanup()  // 不执行

getConfig := sync.OnceValue(func() *Config {
    return loadConfig()
})
cfg := getConfig()  // 第一次加载
cfg2 := getConfig() // 返回缓存结果
```

---

## 五、sync.Cond — 条件变量

```go
type Queue struct {
    mu    sync.Mutex
    cond  *sync.Cond
    items []int
}

func NewQueue() *Queue {
    q := &Queue{}
    q.cond = sync.NewCond(&q.mu)
    return q
}

// Enqueue 入队并通知等待者
func (q *Queue) Enqueue(item int) {
    q.mu.Lock()
    defer q.mu.Unlock()
    q.items = append(q.items, item)
    q.cond.Signal()  // 唤醒一个等待者
    // q.cond.Broadcast()  // 唤醒所有等待者
}

// Dequeue 出队，队列空时等待
func (q *Queue) Dequeue() int {
    q.mu.Lock()
    defer q.mu.Unlock()

    // ⚠️ 必须用 for 循环，不能用 if
    // 因为被唤醒后条件可能已经被其他 goroutine 改变了（虚假唤醒）
    for len(q.items) == 0 {
        q.cond.Wait()  // 释放锁 + 挂起 + 被唤醒后重新加锁
    }

    item := q.items[0]
    q.items = q.items[1:]
    return item
}
```

> 💡 实际项目中 `sync.Cond` 很少直接使用，通常用 channel 替代。但理解它有助于理解并发原语设计。

---

## 六、sync.Pool — 对象池

### 6.1 基本用法

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processRequest(data []byte) {
    // 从池中获取
    buf := bufferPool.Get().(*bytes.Buffer)
    buf.Reset()  // 重置状态！

    // 使用
    buf.Write(data)
    result := buf.String()

    // 放回池中（复用）
    bufferPool.Put(buf)

    _ = result
}
```

### 6.2 Pool 特性

```go
// 1. Pool 中的对象随时可能被 GC 回收（不要存储需要持久化的数据）
// 2. Pool 是并发安全的
// 3. Get 可能返回 New 创建的新对象，也可能返回 Put 放回的旧对象
// 4. 每个 P 有一个本地 pool + 一个共享 pool（减少锁竞争）

// ⚠️ 不适合做连接池（对象可能被 GC），适合做临时对象复用
// 典型场景：
// - bytes.Buffer 复用
// - 临时 slice 复用
// - fmt 包内部使用 Pool 复用 pp 对象
```

### 6.3 实际案例

```go
// 标准库 fmt 包中的使用
// fmt.Println 内部会从 Pool 获取一个 printer 对象
// 打印完后放回 Pool，避免反复分配

// encoding/json 包也使用 Pool 复用 encodeState
```

---

## 七、sync.Map — 并发安全 Map

```go
var m sync.Map

// 存储
m.Store("key1", "value1")

// 加载
value, ok := m.Load("key1")

// 加载或存储（原子操作）
actual, loaded := m.LoadOrStore("key2", "default")

// 删除
m.Delete("key1")

// 遍历
m.Range(func(key, value interface{}) bool {
    fmt.Printf("%v: %v\n", key, value)
    return true  // 返回 false 停止遍历
})

// Go 1.20+ LoadAndDelete
value, loaded := m.LoadAndDelete("key")

// Go 1.20+ CompareAndSwap
swapped := m.CompareAndSwap("key", oldValue, newValue)

// Go 1.20+ CompareAndDelete
deleted := m.CompareAndDelete("key", value)
```

### sync.Map 适用场景

```
✅ 适合:
- 读多写少
- 多个 goroutine 读写不重叠的 key 集合
- 缓存场景

❌ 不适合:
- 频繁写入（尤其是更新同一个 key）
- 需要遍历所有元素
- 需要 len() 获取大小
→ 这些场景用 map + sync.RWMutex 更好
```

---

## 八、原子操作 — sync/atomic

```go
// 比 Mutex 更轻量，适合简单的计数器/标志位

var counter int64

// 原子加
atomic.AddInt64(&counter, 1)

// 原子加载
val := atomic.LoadInt64(&counter)

// 原子存储
atomic.StoreInt64(&counter, 100)

// CAS (Compare-And-Swap)
swapped := atomic.CompareAndSwapInt64(&counter, 100, 200)

// Go 1.19+ atomic.Int64 类型（更友好的 API）
var atomicCounter atomic.Int64
atomicCounter.Add(1)
atomicCounter.Load()
atomicCounter.Store(100)
atomicCounter.CompareAndSwap(100, 200)

// atomic.Value — 原子读写任意类型
var config atomic.Value
config.Store(&Config{Debug: true})
cfg := config.Load().(*Config)
```

---

## 九、选择指南

```
需要并发安全？
├── 简单计数/标志 → sync/atomic
├── 读写共享数据
│   ├── 读多写少 → sync.RWMutex 或 sync.Map
│   └── 写也频繁 → sync.Mutex + map
├── 等待多个 goroutine 完成 → sync.WaitGroup
├── 只执行一次初始化 → sync.Once
├── 通知/等待条件满足 → channel（优先）或 sync.Cond
└── 临时对象复用 → sync.Pool
```

---

## 十、思考与练习

### 🤔 思考题

1. Mutex 的饥饿模式什么时候触发？为什么需要这个机制？
2. `sync.Pool` 的对象什么时候会被 GC 回收？为什么不适合做数据库连接池？
3. `sync.Map` 内部如何实现读无锁的？（提示：read map 和 dirty map）

### 💻 编码练习

```go
// 练习1：实现一个并发安全的缓存
// type Cache struct，支持 Get/Set/Delete，有 TTL 过期
// 使用 sync.RWMutex

// 练习2：用 sync.Pool 优化一个 JSON 编码函数
// 复用 bytes.Buffer，对比有无 Pool 的性能差异

// 练习3：实现一个并发计数器
// 分别用 Mutex 和 atomic 实现，benchmark 对比性能
```

---

## 十一、关键要点总结

| 同步原语 | 用途 | 要点 |
|----------|------|------|
| Mutex | 互斥访问 | 不可重入，不可复制 |
| RWMutex | 读写分离 | 读多写少时用 |
| WaitGroup | 等待完成 | Add 在 goroutine 外调用 |
| Once | 单次初始化 | panic 也算执行过 |
| Cond | 条件等待 | 必须在 for 循环中 Wait |
| Pool | 对象复用 | 对象可能被 GC，Get 后要 Reset |
| Map | 并发 map | 读多写少场景 |
| atomic | 原子操作 | 最轻量，适合计数器 |

---

---

## 导航

⬅️ 上一篇 [[02-Channel原理与模式]] ｜ ➡️ 下一篇 [[04-Context机制]] ｜ 🏠 [[Golang README|Go 学习路线图]]
