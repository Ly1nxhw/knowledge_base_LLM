---
tags:
  - golang
  - 并发编程
  - channel
  - select
  - pipeline
  - CSP
aliases:
  - Channel原理与模式
  - Go Channel
  - Go 通道
  - CSP 模型
phase: 2
---

# 02 - Channel 原理与模式

> **学习目标**：深入理解 channel 的底层实现、缓冲机制、以及常见的 channel 通信模式。

> [!info] 🔗 关联知识
> - Goroutine → [[01-Goroutine调度模型(GMP)]]
> - sync 原语 → [[03-sync包详解|WaitGroup/Mutex]]
> - Context 取消 → [[04-Context机制|Done channel]]
> - 并发模式 → [[05-并发设计模式|Fan-out/Fan-in]]
> - chan 类型 → [[01-类型系统与变量|引用类型]]
> - 缓冲区原理 → [[04-Slice与Map底层原理|环形缓冲区]]

---

## 一、Channel 基础

### 1.1 "Don't communicate by sharing memory; share memory by communicating."

Go 的核心并发哲学：通过 channel 通信来共享数据，而非通过共享内存来通信。

```go
// 创建 channel
ch := make(chan int)       // 无缓冲 channel
ch := make(chan int, 10)   // 缓冲大小为 10 的 channel

// 发送与接收
ch <- 42      // 发送
value := <-ch // 接收
value, ok := <-ch  // 接收并检查 channel 是否关闭

// 关闭 channel
close(ch)
```

### 1.2 无缓冲 vs 有缓冲

```
无缓冲 Channel (Synchronous)
┌──────┐          ┌──────┐
│ G1   │ ──send── │ G2   │
│      │          │      │
│ 阻塞  │  ◄────►  │ 阻塞  │  发送方和接收方必须同时准备好
└──────┘          └──────┘
同步交换，像是"面对面交接"

有缓冲 Channel (Asynchronous)
┌──────┐   ┌─────────────┐   ┌──────┐
│ G1   │──▶│ □ □ □ □ □   │──▶│ G2   │
│      │   │ buffer(cap=5)│   │      │
└──────┘   └─────────────┘   └──────┘
缓冲未满时发送不阻塞，缓冲非空时接收不阻塞
像是"邮箱"
```

```go
// 无缓冲：发送和接收同步发生
ch := make(chan int)
go func() { ch <- 1 }() // 发送方阻塞，直到有人接收
val := <-ch              // 接收后，发送方才继续

// 有缓冲：发送在缓冲未满时不阻塞
ch := make(chan int, 3)
ch <- 1  // 不阻塞
ch <- 2  // 不阻塞
ch <- 3  // 不阻塞
ch <- 4  // ⚠️ 阻塞！缓冲已满
```

### 1.3 Channel 方向

```go
// 双向 channel
func process(ch chan int) {}

// 只发送 channel（限制函数只能往 channel 写）
func producer(ch chan<- int) {
    ch <- 42
    // <-ch  // ❌ 编译错误
}

// 只接收 channel（限制函数只能从 channel 读）
func consumer(ch <-chan int) {
    val := <-ch
    // ch <- 1  // ❌ 编译错误
    _ = val
}

// 双向 channel 可以隐式转换为单向
ch := make(chan int)
go producer(ch)  // chan int → chan<- int
go consumer(ch)  // chan int → <-chan int
```

---

## 二、Channel 底层实现

### 2.1 hchan 结构体

```go
// runtime/chan.go
type hchan struct {
    qcount   uint    // 当前队列中的元素数量
    dataqsiz uint    // 环形缓冲区大小 (cap)
    buf      unsafe.Pointer  // 环形缓冲区指针
    elemsize uint16  // 元素大小
    closed   uint32  // 是否已关闭
    elemtype *_type  // 元素类型
    sendx    uint    // 发送索引（环形缓冲区）
    recvx    uint    // 接收索引（环形缓冲区）
    recvq    waitq   // 等待接收的 goroutine 队列
    sendq    waitq   // 等待发送的 goroutine 队列
    lock     mutex   // 互斥锁
}
```

### 2.2 环形缓冲区

```
make(chan int, 4) 创建的缓冲区:

buf: ┌───┬───┬───┬───┐
     │ A │ B │   │   │
     └───┴───┴───┴───┘
       ↑           ↑
     recvx=0     sendx=2

发送 C: 
buf: ┌───┬───┬───┬───┐
     │ A │ B │ C │   │
     └───┴───┴───┴───┘
       ↑               ↑
     recvx=0         sendx=3

接收 → A:
buf: ┌───┬───┬───┬───┐
     │   │ B │ C │   │
     └───┴───┴───┴───┘
           ↑           ↑
         recvx=1     sendx=3

环形: sendx 到达末尾后回到 0
```

### 2.3 发送与接收流程

```
发送 ch <- value:
1. 加锁
2. 如果 recvq 中有等待的接收者 G:
   → 直接将 value 拷贝给 G，唤醒 G (不经过缓冲区)
3. 如果缓冲区未满:
   → 将 value 拷贝到 buf[sendx]，sendx 前进
4. 如果缓冲区已满:
   → 当前 G 挂起，加入 sendq 等待队列
5. 解锁

接收 value := <-ch:
1. 加锁
2. 如果 sendq 中有等待的发送者 G:
   → 有缓冲区: 取 buf[recvx]，将 G 的值放入 buf[sendx]，唤醒 G
   → 无缓冲区: 直接从 G 拷贝值
3. 如果缓冲区非空:
   → 从 buf[recvx] 取值，recvx 前进
4. 如果缓冲区为空:
   → 当前 G 挂起，加入 recvq 等待队列
5. 解锁
```

---

## 三、Channel 操作规则

### 3.1 操作与状态矩阵

| 操作 | nil channel | 已关闭 channel | 正常 channel |
|------|-------------|----------------|-------------|
| `ch <- v` (发送) | **永久阻塞** | **panic** | 阻塞或成功 |
| `<-ch` (接收) | **永久阻塞** | 返回零值 + false | 阻塞或成功 |
| `close(ch)` | **panic** | **panic** | 成功关闭 |
| `len(ch)` | 0 | 缓冲剩余 | 缓冲中元素数 |
| `cap(ch)` | 0 | 缓冲容量 | 缓冲容量 |

> ⚠️ **关键规则**：只有发送方应该关闭 channel。永远不要在接收方关闭 channel。

### 3.2 for range 遍历

```go
ch := make(chan int, 5)
go func() {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)  // 必须关闭，否则 range 永远阻塞
}()

// for range 自动检测 channel 关闭
for v := range ch {
    fmt.Println(v)  // 0, 1, 2, 3, 4
}
// channel 关闭后自动退出循环
```

---

## 四、select 多路复用

### 4.1 基本用法

```go
select {
case msg := <-ch1:
    fmt.Println("从 ch1 收到:", msg)
case msg := <-ch2:
    fmt.Println("从 ch2 收到:", msg)
case ch3 <- 42:
    fmt.Println("发送到 ch3 成功")
default:
    fmt.Println("没有 channel 就绪")
}
```

### 4.2 select 的特性

```go
// 1. 随机选择：多个 case 同时就绪时，随机选一个
// 2. 没有 default 时阻塞，直到某个 case 就绪
// 3. 有 default 时不阻塞（非阻塞操作）

// 非阻塞发送
select {
case ch <- value:
    // 发送成功
default:
    // channel 满了，丢弃或其他处理
}

// 非阻塞接收
select {
case v := <-ch:
    process(v)
default:
    // channel 空，做其他事
}
```

### 4.3 超时控制

```go
select {
case result := <-ch:
    fmt.Println("收到结果:", result)
case <-time.After(3 * time.Second):
    fmt.Println("超时!")
}
```

---

## 五、常用 Channel 模式

### 5.1 Generator（生成器）

```go
func fibonacci() <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        a, b := 0, 1
        for i := 0; i < 20; i++ {
            ch <- a
            a, b = b, a+b
        }
    }()
    return ch
}

for v := range fibonacci() {
    fmt.Println(v)
}
```

### 5.2 Fan-out / Fan-in（扇出/扇入）

```go
// Fan-out: 一个输入分发到多个 worker
func fanOut(input <-chan int, workers int) []<-chan int {
    outputs := make([]<-chan int, workers)
    for i := 0; i < workers; i++ {
        outputs[i] = worker(input)
    }
    return outputs
}

func worker(input <-chan int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for v := range input {
            output <- v * v  // 处理
        }
    }()
    return output
}

// Fan-in: 多个 channel 合并为一个
func fanIn(channels ...<-chan int) <-chan int {
    merged := make(chan int)
    var wg sync.WaitGroup

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                merged <- v
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(merged)
    }()

    return merged
}
```

### 5.3 Pipeline（管道）

```go
// 阶段1: 生成数据
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

// 阶段2: 平方
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

// 阶段3: 过滤
func filter(in <-chan int, predicate func(int) bool) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            if predicate(n) {
                out <- n
            }
        }
    }()
    return out
}

// 组合管道
pipeline := filter(
    square(generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)),
    func(n int) bool { return n > 20 },
)
for v := range pipeline {
    fmt.Println(v)  // 25, 36, 49, 64, 81, 100
}
```

### 5.4 Done Channel（取消信号）

```go
func doWork(done <-chan struct{}, input <-chan int) <-chan int {
    output := make(chan int)
    go func() {
        defer close(output)
        for {
            select {
            case <-done:
                return  // 收到取消信号
            case v, ok := <-input:
                if !ok {
                    return
                }
                output <- v * 2
            }
        }
    }()
    return output
}

done := make(chan struct{})
// ... 使用 output ...
close(done)  // 广播取消信号给所有监听 done 的 goroutine
```

### 5.5 Semaphore（信号量）

```go
// 用缓冲 channel 实现并发限制
type Semaphore chan struct{}

func NewSemaphore(max int) Semaphore {
    return make(Semaphore, max)
}

func (s Semaphore) Acquire() { s <- struct{}{} }
func (s Semaphore) Release() { <-s }

// 使用：最多同时 3 个 goroutine 执行
sem := NewSemaphore(3)
for i := 0; i < 100; i++ {
    go func(id int) {
        sem.Acquire()
        defer sem.Release()
        doHeavyWork(id)
    }(i)
}
```

### 5.6 Or-Done Channel

```go
// 合并多个 done channel，任意一个关闭则触发
func or(channels ...<-chan struct{}) <-chan struct{} {
    switch len(channels) {
    case 0:
        return nil
    case 1:
        return channels[0]
    }

    orDone := make(chan struct{})
    go func() {
        defer close(orDone)
        switch len(channels) {
        case 2:
            select {
            case <-channels[0]:
            case <-channels[1]:
            }
        default:
            select {
            case <-channels[0]:
            case <-channels[1]:
            case <-channels[2]:
            case <-or(append(channels[3:], orDone)...):
            }
        }
    }()
    return orDone
}
```

---

## 六、思考与练习

### 🤔 思考题

1. 无缓冲 channel 和缓冲大小为 1 的 channel 有什么区别？
2. 为什么只能由发送方关闭 channel？如果接收方关闭会怎样？
3. select 中所有 case 都阻塞且没有 default，程序会怎样？

### 💻 编码练习

```go
// 练习1：实现一个 channel 版本的求和
// 将一个大 slice 分成 N 份，每份在一个 goroutine 中求和
// 最后用 channel 汇总结果

// 练习2：实现一个超时版本的 channel 操作
// func sendWithTimeout(ch chan<-int, val int, timeout time.Duration) bool

// 练习3：实现一个 Pipeline
// 输入: 自然数序列
// Pipeline: 过滤素数 → 计算平方 → 格式化输出
```

---

## 七、关键要点总结

| 要点 | 描述 |
|------|------|
| CSP 模型 | 通过通信共享内存 |
| 无缓冲同步 | 发送和接收必须同时就绪 |
| 有缓冲异步 | 缓冲未满时发送不阻塞 |
| 底层 hchan | 环形缓冲区 + 等待队列 + 互斥锁 |
| select | 多路复用，随机选择就绪 case |
| 发送方关闭 | 只能由发送方 close，不要在接收方关 |
| Pipeline | 多阶段 channel 串联，数据流处理 |
| Fan-out/in | 并行处理 + 结果合并 |

---

---

## 导航

⬅️ 上一篇 [[01-Goroutine调度模型(GMP)]] ｜ ➡️ 下一篇 [[03-sync包详解]] ｜ 🏠 [[Golang README|Go 学习路线图]]
