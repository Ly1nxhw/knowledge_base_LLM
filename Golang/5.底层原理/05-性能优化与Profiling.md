---
tags:
  - golang
  - 底层原理
  - 性能优化
  - pprof
  - benchmark
aliases:
  - 性能优化与Profiling
  - Go 性能优化
  - Go Profiling
  - Go pprof
  - Go benchmark
phase: 底层
---

# 05 - 性能优化与 Profiling

> **学习目标**：掌握 Go 的性能分析工具链（pprof、trace、benchmark），形成系统化的性能优化方法论。

> [!info] 🔗 关联知识
> - 内存管理 → [[01-内存管理与GC|GC 调优]]
> - 逃逸分析 → [[03-逃逸分析|减少堆分配]]
> - 接口开销 → [[02-接口底层实现|动态派发]]
> - 编译优化 → [[04-编译原理概述|内联/BCE]]
> - sync.Pool → [[03-sync包详解|对象复用]]
> - Slice 预分配 → [[04-Slice与Map底层原理|预分配]]

---

## 一、性能优化方法论

```
1. 先让它对 (Make it correct)
2. 再让它清晰 (Make it clear)
3. 最后让它快 (Make it fast)
                    — Kent Beck

优化循环:
┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│ 设定目标  │──▶│ Profiling │──▶│ 找到瓶颈  │──▶│ 优化     │──┐
└──────────┘   └──────────┘   └──────────┘   └──────────┘  │
      ▲                                                      │
      └──────────────────── 验证效果 ◀─────────────────────┘
```

> ⚠️ "Premature optimization is the root of all evil" — Knuth
> 永远先 profiling，用数据说话，不要凭直觉优化。

---

## 二、Benchmark

### 2.1 编写基准测试

```go
// main_test.go
func BenchmarkConcat(b *testing.B) {
    for i := 0; i < b.N; i++ {
        concat("hello", "world")
    }
}

func BenchmarkConcatBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        concatBuilder("hello", "world")
    }
}

// 子基准测试
func BenchmarkSort(b *testing.B) {
    sizes := []int{100, 1000, 10000}
    for _, size := range sizes {
        b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
            data := generateData(size)
            b.ResetTimer()
            for i := 0; i < b.N; i++ {
                sort.Ints(data)
            }
        })
    }
}
```

### 2.2 运行基准测试

```bash
# 运行所有基准测试
go test -bench=. ./...

# 指定运行
go test -bench=BenchmarkConcat -benchmem

# 输出:
# BenchmarkConcat-8         5000000  300 ns/op  128 B/op  3 allocs/op
# BenchmarkConcatBuilder-8 20000000   80 ns/op   64 B/op  1 allocs/op
#                          ─── 次数 ── 耗时/次 ── 内存/次 ── 分配次数/次

# 对比 (使用 benchstat)
go test -bench=. -count=5 ./... > old.txt
# ... 修改代码 ...
go test -bench=. -count=5 ./... > new.txt
benchstat old.txt new.txt
```

---

## 三、pprof 性能分析

### 3.1 CPU Profiling

```go
// 方式1：测试时生成
// go test -bench=. -cpuprofile=cpu.prof

// 方式2：代码中手动控制
import "runtime/pprof"

f, _ := os.Create("cpu.prof")
pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()

// 方式3：HTTP 服务（推荐）
import _ "net/http/pprof"

go func() {
    http.ListenAndServe("localhost:6060", nil)
}()
```

### 3.2 内存 Profiling

```bash
# 测试生成
go test -bench=. -memprofile=mem.prof

# HTTP 获取
curl http://localhost:6060/debug/pprof/heap > heap.prof

# 分析
go tool pprof mem.prof
```

### 3.3 pprof 分析命令

```bash
# 交互式分析
go tool pprof cpu.prof

# 常用命令:
(pprof) top 10           # 最耗时的 10 个函数
(pprof) list funcName    # 查看函数逐行耗时
(pprof) web              # 浏览器看调用图
(pprof) flame            # 火焰图

# 直接从运行中的服务分析
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
go tool pprof http://localhost:6060/debug/pprof/heap
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

### 3.4 pprof 端点一览

| 端点 | 说明 |
|------|------|
| `/debug/pprof/profile` | CPU profiling (默认 30s) |
| `/debug/pprof/heap` | 内存分配 |
| `/debug/pprof/goroutine` | goroutine 堆栈 |
| `/debug/pprof/block` | 阻塞分析 |
| `/debug/pprof/mutex` | 锁竞争分析 |
| `/debug/pprof/trace` | 执行追踪 |

---

## 四、Go Trace

```bash
# 生成 trace
go test -trace=trace.out ./...
# 或 HTTP
curl http://localhost:6060/debug/pprof/trace?seconds=5 > trace.out

# 分析
go tool trace trace.out
# 浏览器打开，可以看到:
# - Goroutine 调度
# - 系统调用
# - GC 活动
# - 网络 I/O
# - 锁竞争
```

---

## 五、常见优化手段

### 5.1 字符串拼接

```go
// ❌ 慢：每次创建新字符串
result := ""
for _, s := range strs {
    result += s  // O(n²)
}

// ✅ 快：strings.Builder
var b strings.Builder
b.Grow(estimatedSize)  // 预分配
for _, s := range strs {
    b.WriteString(s)
}
result := b.String()
```

### 5.2 避免不必要的内存分配

```go
// ❌ 每次分配新 slice
func process(data []byte) []byte {
    result := make([]byte, len(data))
    // ...
    return result
}

// ✅ 传入缓冲区
func process(data, buf []byte) []byte {
    buf = buf[:0]  // 复用底层数组
    // ...
    return buf
}
```

### 5.3 并发优化

```go
// ❌ 共享变量 + Mutex（高竞争）
var mu sync.Mutex
var counter int

// ✅ atomic（无锁）
var counter atomic.Int64
counter.Add(1)

// ✅ 分片减少竞争
type ShardedCounter struct {
    shards [16]struct {
        count atomic.Int64
        _     [56]byte  // 避免 false sharing
    }
}
```

### 5.4 I/O 优化

```go
// ❌ 逐字节写入
for _, b := range data {
    file.Write([]byte{b})
}

// ✅ bufio.Writer
w := bufio.NewWriterSize(file, 64*1024)  // 64KB 缓冲
w.Write(data)
w.Flush()
```

### 5.5 结构化日志（Go 1.21+ slog）

```go
// Go 1.21+ 标准库内置结构化日志
import "log/slog"

// 替代 log.Println（性能更好、结构化输出）
slog.Info("request handled",
    "method", r.Method,
    "path", r.URL.Path,
    "duration", time.Since(start),
)
// 输出: time=2024-01-01T00:00:00Z level=INFO msg="request handled" method=GET path=/api/users duration=1.23ms

// JSON 格式（适合日志采集系统）
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
slog.SetDefault(logger)

// 带上下文的 logger（请求链路追踪）
ctx := context.WithValue(r.Context(), "request_id", "abc123")
slog.InfoContext(ctx, "processing", "user_id", 42)
```

### 5.6 JSON 性能

```go
// 标准库 encoding/json: 使用反射，较慢
// 替代方案:
// - json-iterator/go: 兼容标准库，快 6x
// - bytedance/sonic: 非常快（利用 JIT）
// - 手写 MarshalJSON/UnmarshalJSON

func (u *User) MarshalJSON() ([]byte, error) {
    var buf bytes.Buffer
    buf.WriteString(`{"id":`)
    buf.WriteString(strconv.FormatInt(u.ID, 10))
    buf.WriteString(`,"name":"`)
    buf.WriteString(u.Name)
    buf.WriteString(`"}`)
    return buf.Bytes(), nil
}
```

---

## 六、性能检查清单

```
□ 先 benchmark，建立基线
□ pprof CPU profiling → 找到热点函数
□ pprof heap profiling → 找到内存热点
□ 检查 GC 频率 (GODEBUG=gctrace=1)
□ 检查 goroutine 数量 (/debug/pprof/goroutine)
□ 检查是否有锁竞争 (/debug/pprof/mutex)
□ 检查逃逸 (go build -gcflags="-m")
□ 优化后再 benchmark，对比结果
```

---

## 七、关键要点总结

| 要点 | 描述 |
|------|------|
| benchmark | `go test -bench=. -benchmem` |
| CPU profiling | `pprof` + `top` + `flame` |
| 内存 profiling | `heap` 端点 + allocs |
| 字符串 | `strings.Builder` 替代 `+` |
| 预分配 | `make([]T, 0, cap)` |
| atomic | 替代 Mutex 做计数器 |
| 方法论 | 先 profiling，再优化，用数据说话 |

---

## 八、面试高频考点

**Q1: Go 有哪些性能分析工具？分别用于什么场景？**

**A**: ① `pprof`：CPU 热点、内存分配、goroutine 数量、锁竞争 ② `trace`：goroutine 调度、GC 活动、系统调用时序图 ③ `benchmark`：函数级微基准测试，量化优化效果 ④ `benchstat`：多次 benchmark 结果的统计对比。

**Q2: 如何在线上服务做性能分析？**

**A**: 导入 `_ "net/http/pprof"` 并启动一个 HTTP 端口（如 6060），通过 `go tool pprof http://host:6060/debug/pprof/profile?seconds=30` 抓取 CPU profile。生产环境注意限制访问权限（内网/鉴权）。

**Q3: 字符串拼接有哪些方式？性能排序？**

**A**: 快→慢：`strings.Builder`（预分配 Grow）> `bytes.Buffer` > `[]byte` append > `fmt.Sprintf` > `+` 拼接。`+` 拼接每次创建新字符串，复杂度 O(n²)；Builder 内部维护 `[]byte` 仅最终调用 `String()` 时做一次转换。

**Q4: 什么是 false sharing？Go 中怎么避免？**

**A**: 多个 goroutine 修改不同变量但它们在同一个 CPU cache line（64 字节）上，导致 cache 频繁失效。避免方法：在结构体字段间填充 padding 到 64 字节对齐，如 `_ [56]byte`。

**Q5: sync.Pool 适合什么场景？有什么注意事项？**

**A**: 适合短生命周期、频繁创建的临时对象（如 buffer、临时 struct）。注意：① Pool 中的对象随时可能被 GC 回收 ② 取出后要重置状态 ③ 不适合做连接池（生命周期长）。

**Q6: 如何写一个有效的 benchmark？常见陷阱？**

**A**: 陷阱：① 编译器优化掉了未使用的结果（用 package 级 sink 变量接收）② 忘记 `b.ResetTimer()`（setup 时间被计入）③ 只跑一次不够稳定（用 `-count=5` + `benchstat`）④ 忘记 `-benchmem`（看不到内存分配）。

---

## 导航

⬅️ 上一篇 [[04-编译原理概述]] ｜ 🏠 [[Golang README|Go 学习路线图]]
