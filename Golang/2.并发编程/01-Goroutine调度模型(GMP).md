---
tags:
  - golang
  - 并发编程
  - goroutine
  - GMP
  - 调度器
aliases:
  - Goroutine调度模型
  - Go Goroutine
  - GMP 模型
  - Go 调度器
phase: 2
---

# 01 - Goroutine 调度模型 (GMP)

> **学习目标**：理解 goroutine 的本质、GMP 调度模型的工作原理，以及 goroutine 与 OS 线程的关系。

> [!info] 🔗 关联知识
> - Channel 通信 → [[02-Channel原理与模式]]
> - 同步原语 → [[03-sync包详解|sync.WaitGroup]]
> - 取消控制 → [[04-Context机制]]
> - 并发模式 → [[05-并发设计模式|Worker Pool]]
> - 内存与栈 → [[01-内存管理与GC|栈增长机制]]
> - HTTP 并发 → [[01-net-http源码分析|一连接一协程]]

---

## 一、为什么需要 Goroutine

### 1.1 线程的代价

| 特性 | OS 线程 | Goroutine |
|------|---------|-----------|
| 初始栈大小 | ~1MB（固定） | ~2KB（动态增长） |
| 创建/销毁 | 内核态切换，慢 | 用户态，极快 |
| 切换成本 | ~1-10μs（内核态） | ~200ns（用户态） |
| 数量级 | 数千个即吃力 | 轻松百万级 |
| 调度 | OS 内核调度 | Go runtime 调度 |

```go
// 创建 100 万个 goroutine 完全没有问题
for i := 0; i < 1_000_000; i++ {
    go func(id int) {
        time.Sleep(time.Second)
    }(i)
}
```

### 1.2 并发 vs 并行

```
并发 (Concurrency)              并行 (Parallelism)
┌─────────────────────┐        ┌─────────────────────┐
│  单核 CPU            │        │  多核 CPU            │
│                     │        │                     │
│  G1 ──┐             │        │  Core1: G1 ────────  │
│       │ 交替执行     │        │  Core2: G2 ────────  │
│  G2 ──┘             │        │  Core3: G3 ────────  │
│                     │        │                     │
│ "结构上同时管理多件事" │        │  "物理上同时做多件事"  │
└─────────────────────┘        └─────────────────────┘
```

> 💡 **Rob Pike**: "Concurrency is about dealing with lots of things at once. Parallelism is about doing lots of things at once."

---

## 二、Goroutine 基础

### 2.1 创建与启动

```go
// 使用 go 关键字启动 goroutine
go functionName(args)

// 匿名函数启动
go func(msg string) {
    fmt.Println(msg)
}("hello")

// ⚠️ main goroutine 退出时，所有其他 goroutine 立即终止
func main() {
    go fmt.Println("hello")  // 可能来不及打印
    // main 立即退出
}

// 等待方式1：time.Sleep（不推荐）
func main() {
    go fmt.Println("hello")
    time.Sleep(time.Second)  // 不可靠
}

// 等待方式2：sync.WaitGroup（推荐）
func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go func() {
        defer wg.Done()
        fmt.Println("hello")
    }()
    wg.Wait()
}
```

### 2.2 Goroutine 的栈管理

```
Go 栈增长机制（连续栈 / Contiguous Stack）

初始状态:
┌──────────┐
│  2KB 栈   │  ← goroutine 初始栈仅 2KB
└──────────┘

栈空间不够时:
1. 分配一个 2倍大小的新栈
2. 将旧栈数据复制到新栈
3. 调整所有指向旧栈的指针
4. 释放旧栈

┌──────────────────────┐
│       4KB 新栈         │
└──────────────────────┘

最大可增长到 1GB (默认)
```

```go
// 可以通过 runtime 设置最大栈大小
// debug.SetMaxStack(bytes)

// 查看当前 goroutine 数量
fmt.Println(runtime.NumGoroutine())
```

---

## 三、GMP 调度模型

### 3.1 三个核心概念

```
G (Goroutine)          M (Machine/Thread)      P (Processor)
┌─────────────┐       ┌─────────────┐       ┌──────────────┐
│ - 栈空间     │       │ - OS 线程    │       │ - 本地运行队列 │
│ - 程序计数器  │       │ - 执行 G     │       │ - 关联一个 M  │
│ - 状态       │       │ - 需要绑定 P  │       │ - 数量=GOMAXPROCS│
│ - 所属 P     │       │ - 1:1 对应内核│       │ - 管理资源     │
└─────────────┘       └─────────────┘       └──────────────┘

G: 用户级协程，包含执行的函数和上下文
M: 操作系统线程，实际执行代码
P: 逻辑处理器，连接 G 和 M 的桥梁
```

### 3.2 调度架构全景

```
                    ┌──────────────┐
                    │  全局运行队列  │  Global Run Queue
                    │  G  G  G  G  │
                    └──────┬───────┘
                           │ 偷取/放入
          ┌────────────────┼────────────────┐
          ▼                ▼                ▼
    ┌──────────┐    ┌──────────┐    ┌──────────┐
    │   P0     │    │   P1     │    │   P2     │
    │┌────────┐│    │┌────────┐│    │┌────────┐│
    ││本地队列 ││    ││本地队列 ││    ││本地队列 ││
    ││G G G G ││    ││G G     ││    ││G G G   ││
    │└────────┘│    │└────────┘│    │└────────┘│
    └────┬─────┘    └────┬─────┘    └────┬─────┘
         │               │               │
    ┌────▼─────┐    ┌────▼─────┐    ┌────▼─────┐
    │   M0     │    │   M1     │    │   M2     │
    │ (线程)   │    │ (线程)   │    │ (线程)   │
    │ 执行 G   │    │ 执行 G   │    │ 执行 G   │
    └──────────┘    └──────────┘    └──────────┘
         │               │               │
    ═════╪═══════════════╪═══════════════╪═════
         ▼               ▼               ▼
      OS Core 0       OS Core 1       OS Core 2
```

### 3.3 P 的数量

```go
// P 的数量默认等于 CPU 核心数
fmt.Println(runtime.GOMAXPROCS(0))  // 获取当前值（不修改）

// 可以修改（通常不需要）
runtime.GOMAXPROCS(4)  // 设置为 4

// 也可以通过环境变量设置
// GOMAXPROCS=4 ./myapp
```

### 3.4 调度时机

Goroutine 在以下情况下会被调度（让出 CPU）：

| 时机 | 说明 |
|------|------|
| channel 操作 | 发送/接收阻塞时 |
| 系统调用 | 如文件 I/O、网络 I/O |
| `time.Sleep` | 主动休眠 |
| `runtime.Gosched()` | 主动让出 |
| 函数调用 | 在函数入口检查栈空间时（抢占点） |
| GC | STW 和并发标记阶段 |
| Go 1.14+ 异步抢占 | 基于信号的抢占，10ms 时间片 |

### 3.5 关键调度策略

#### Work Stealing（工作窃取）

```
P0 本地队列空了:
1. 先从全局队列取（取 min(len(GQ)/GOMAXPROCS+1, len(GQ)/2) 个）
2. 全局队列也空了 → 随机选一个 P，偷它一半的 G

P0: []        P1: [G1, G2, G3, G4]
       ↓ steal half
P0: [G3, G4]  P1: [G1, G2]
```

#### Hand-off（交接）

```
当 M 因系统调用阻塞时:
1. P 与 M 解绑
2. P 寻找空闲的 M（或创建新 M）继续执行队列中的 G
3. 阻塞的 M 完成系统调用后，尝试获取一个空闲 P

执行前:  P0 ─── M0 (执行系统调用，阻塞)
         ↓ hand-off
交接后:  P0 ─── M1 (新线程继续执行队列)
         M0 (阻塞中，完成后变为空闲)
```

---

## 四、Goroutine 的生命周期

```
                    ┌──────────┐
     go func()      │          │
    ─────────────▶  │ Runnable │ ◄── 被唤醒/IO就绪
                    │ (就绪态)  │
                    └────┬─────┘
                         │ 被调度执行
                         ▼
                    ┌──────────┐
                    │          │
                    │ Running  │ ◄── 抢占后重新调度
                    │ (运行态)  │
                    └────┬─────┘
                    ╱    │    ╲
                   ╱     │     ╲
                  ▼      ▼      ▼
          ┌────────┐ ┌──────┐ ┌────────┐
          │Waiting │ │ Dead │ │Syscall │
          │(等待态) │ │(终止) │ │(系统调用)│
          └────────┘ └──────┘ └────────┘
          chan/lock    return   I/O 等
```

### Goroutine 状态

| 状态 | 说明 |
|------|------|
| `Gidle` | 刚分配，未使用 |
| `Grunnable` | 在运行队列中，等待被调度 |
| `Grunning` | 正在某个 M 上执行 |
| `Gsyscall` | 正在执行系统调用 |
| `Gwaiting` | 阻塞等待（channel、锁、timer 等） |
| `Gdead` | 执行完毕 |

---

## 五、runtime 包常用函数

```go
// 获取当前 CPU 核心数
runtime.NumCPU()

// 获取/设置 P 的数量
runtime.GOMAXPROCS(0)  // 获取
runtime.GOMAXPROCS(n)  // 设置

// 获取当前 goroutine 数量
runtime.NumGoroutine()

// 让出 CPU（当前 goroutine 重新排队）
runtime.Gosched()

// 将当前 goroutine 绑定到当前 OS 线程
runtime.LockOSThread()
runtime.UnlockOSThread()

// 设置 finalizer（GC 相关）
runtime.SetFinalizer(obj, finalizer)

// 获取调用栈信息
buf := make([]byte, 1024)
runtime.Stack(buf, false)  // false=当前goroutine, true=所有
```

---

## 六、Goroutine 泄漏

### 6.1 常见泄漏场景

```go
// 泄漏1：向无人接收的 channel 发送
func leak1() {
    ch := make(chan int)
    go func() {
        ch <- 42  // 永远阻塞，无人接收
    }()
    // 函数返回，goroutine 泄漏
}

// 泄漏2：从无人发送的 channel 接收
func leak2() {
    ch := make(chan int)
    go func() {
        <-ch  // 永远阻塞，无人发送
    }()
}

// 泄漏3：无限循环没有退出条件
func leak3() {
    go func() {
        for {
            // 永远不退出
            doWork()
        }
    }()
}
```

### 6.2 防止泄漏

```go
// 方案1：使用 context 取消
func noLeak(ctx context.Context) {
    go func() {
        for {
            select {
            case <-ctx.Done():
                return  // 收到取消信号，退出
            default:
                doWork()
            }
        }
    }()
}

// 方案2：使用 done channel
func noLeak2() {
    done := make(chan struct{})
    go func() {
        defer close(done)
        // ... 工作完成后自然退出
    }()
    <-done  // 等待完成
}
```

---

## 七、调度器追踪与调试

```go
// 方法1：GODEBUG 环境变量
// GODEBUG=schedtrace=1000 ./myapp  // 每1000ms打印调度信息
// GODEBUG=scheddetail=1,schedtrace=1000 ./myapp  // 详细信息

// 输出示例：
// SCHED 0ms: gomaxprocs=4 idleprocs=2 threads=5 spinningthreads=1
//   idlethreads=0 runqueue=0 [2 0 0 1]
//                                       ↑ 每个 P 的本地队列长度

// 方法2：go tool trace
// 在代码中添加：
import "runtime/trace"

func main() {
    f, _ := os.Create("trace.out")
    trace.Start(f)
    defer trace.Stop()
    // ... 程序逻辑
}
// 然后：go tool trace trace.out
```

---

## 八、思考与练习

### 🤔 思考题

1. 为什么 Go 选择 M:N 调度模型而非 1:1 或 N:1？各自的优劣是什么？
2. 如果所有 P 的本地队列都满了（256个），新创建的 G 会去哪里？
3. Go 1.14 引入的基于信号的异步抢占解决了什么问题？在此之前会出现什么bug？

### 💻 编码练习

```go
// 练习1：编写程序验证 goroutine 的轻量性
// 创建 N 个 goroutine（N 从 1000 到 1000000），测量内存使用

// 练习2：使用 GODEBUG=schedtrace 观察调度行为
// 创建 CPU 密集型和 I/O 密集型的 goroutine，对比调度差异

// 练习3：编写一个 goroutine 泄漏检测器
// 记录 goroutine 数量变化，报告是否有泄漏
```

---

## 九、关键要点总结

| 要点 | 描述 |
|------|------|
| Goroutine 轻量 | 2KB 初始栈，用户态调度 |
| GMP 模型 | G=协程, M=线程, P=逻辑处理器 |
| P 的数量 | 默认=CPU核心数 (GOMAXPROCS) |
| Work Stealing | 空闲 P 从其他 P 偷 G |
| Hand-off | 系统调用阻塞时 P 转移到新 M |
| 抢占 | Go 1.14+ 基于信号异步抢占 (10ms) |
| 泄漏防护 | 用 context 或 done channel 控制生命周期 |

---

---

## 导航

⬅️ 上一章 [[05-Struct与方法|语言基础]] ｜ ➡️ 下一篇 [[02-Channel原理与模式]] ｜ 🏠 [[Golang README|Go 学习路线图]]
