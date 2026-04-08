---
tags:
  - golang
  - 并发编程
  - context
  - 超时控制
  - 取消信号
aliases:
  - Context机制
  - Go Context
  - Go 上下文
phase: 2
---

# 04 - Context 机制

> **学习目标**：掌握 Context 的设计哲学、使用方式、传播机制，以及在实际项目中的最佳实践。

> [!info] 🔗 关联知识
> - Channel 取消 → [[02-Channel原理与模式|Done channel]]
> - Goroutine 泄漏 → [[01-Goroutine调度模型(GMP)|泄漏防护]]
> - HTTP 请求 context → [[01-net-http源码分析|r.Context()]]
> - 数据库 context → [[04-数据库交互(GORM)|QueryRowContext]]
> - 错误处理 → [[03-错误处理|context.Err()]]
> - 优雅关闭 → [[05-并发设计模式|Graceful Shutdown]]

---

## 一、为什么需要 Context

### 1.1 问题场景

```
HTTP 请求处理链：

  Client ──▶ Handler ──▶ Service ──▶ Database
               │              │           │
               │              │           │  ← 如果数据库查询超时
               │              │  ← Service 怎么知道要取消?
               │  ← Handler 怎么知道要取消?
```

需要一种机制在 goroutine 之间传递：
1. **取消信号** — 上游取消时，下游也应该取消
2. **截止时间** — 整个请求链共享超时控制
3. **请求范围的值** — 如 request ID、用户认证信息

### 1.2 Context 接口

```go
type Context interface {
    // 返回截止时间（如果设置了的话）
    Deadline() (deadline time.Time, ok bool)

    // 返回一个 channel，当 context 被取消时关闭
    Done() <-chan struct{}

    // Done channel 关闭后，返回取消原因
    Err() error

    // 获取 context 中存储的键值对
    Value(key interface{}) interface{}
}
```

---

## 二、四种 Context 创建方式

### 2.1 context.Background() 和 context.TODO()

```go
// Background: 根 context，通常在 main、init 或顶层请求处理中使用
ctx := context.Background()

// TODO: 不确定用什么 context 时的占位符
ctx := context.TODO()  // "以后再决定"

// 两者功能完全相同，语义区分仅为代码可读性
```

### 2.2 context.WithCancel

```go
// 创建可取消的 context
ctx, cancel := context.WithCancel(context.Background())
defer cancel()  // ⚠️ 必须调用 cancel，否则 context 泄漏！

go func(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("收到取消信号:", ctx.Err())
            return
        default:
            doWork()
        }
    }
}(ctx)

// 某个时刻取消
cancel()  // 关闭 ctx.Done() channel
```

### 2.3 context.WithTimeout

```go
// 超时自动取消
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()  // 最佳实践：即使会超时也要 defer cancel

result, err := queryDatabase(ctx)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        fmt.Println("查询超时")
    }
}
```

### 2.4 context.WithDeadline

```go
// 设置绝对截止时间
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := context.WithDeadline(context.Background(), deadline)
defer cancel()

// WithTimeout 其实是 WithDeadline 的语法糖:
// WithTimeout(parent, timeout)  ==  WithDeadline(parent, time.Now().Add(timeout))
```

### 2.5 context.WithValue

```go
// 存储请求范围的值
type contextKey string

const (
    requestIDKey contextKey = "requestID"
    userKey      contextKey = "user"
)

// 设置值
ctx := context.WithValue(parentCtx, requestIDKey, "abc-123")
ctx = context.WithValue(ctx, userKey, currentUser)

// 获取值
if reqID, ok := ctx.Value(requestIDKey).(string); ok {
    fmt.Println("Request ID:", reqID)
}
```

> ⚠️ **WithValue 注意事项**：
> - key 使用自定义类型，避免与其他包冲突
> - 不要用 context 传递可选参数，只传请求范围的值
> - 存储的值应该是不可变的、并发安全的

---

## 三、Context 树形传播

```
context.Background()
├── WithCancel(ctx1)
│   ├── WithTimeout(ctx2, 5s)
│   │   └── WithValue(ctx3, key, val)
│   └── WithCancel(ctx4)
└── WithDeadline(ctx5, deadline)

取消传播规则：
- 父 context 取消 → 所有子 context 自动取消
- 子 context 取消 → 不影响父 context
- 超时到达 → 自动取消
```

```go
parent, parentCancel := context.WithCancel(context.Background())
child1, _ := context.WithTimeout(parent, 5*time.Second)
child2, child2Cancel := context.WithCancel(parent)

parentCancel()  // 取消 parent → child1 和 child2 都被取消

// child2Cancel() 只取消 child2，不影响 parent 和 child1
_ = child1
_ = child2Cancel
```

---

## 四、Context 在标准库中的使用

### 4.1 net/http

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // 每个请求自带 context
    ctx := r.Context()

    // 设置处理超时
    ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
    defer cancel()

    // 传递给下游
    result, err := queryWithContext(ctx)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(result)
}

// 客户端请求也支持 context
func fetchURL(ctx context.Context, url string) (*http.Response, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }
    return http.DefaultClient.Do(req)
}
```

### 4.2 database/sql

```go
// 数据库操作支持 context
func getUser(ctx context.Context, id int) (*User, error) {
    var user User
    err := db.QueryRowContext(ctx,
        "SELECT id, name FROM users WHERE id = $1", id,
    ).Scan(&user.ID, &user.Name)
    return &user, err
}
```

---

## 五、Context 最佳实践

### 5.1 规则清单

```go
// ✅ DO:
// 1. Context 作为函数的第一个参数
func DoSomething(ctx context.Context, arg string) error {}

// 2. 不要将 Context 存储在 struct 中
// ❌ type Server struct { ctx context.Context }
// ✅ 在每个方法中传递 ctx

// 3. 总是 defer cancel()
ctx, cancel := context.WithTimeout(parentCtx, timeout)
defer cancel()

// 4. 使用自定义 key 类型避免冲突
type myKey struct{}
ctx = context.WithValue(ctx, myKey{}, value)

// 5. 传递不可变的、请求范围的值
// ✅ request ID, 用户认证信息, 追踪 ID
// ❌ 数据库连接, logger, 配置项

// ❌ DON'T:
// 1. 不要传 nil context（用 context.TODO() 代替）
// 2. 不要用 context.Value 替代函数参数
// 3. 不要在 context 中传可变值
```

### 5.2 context 感知的函数模式

```go
// 长时间运行的任务应该定期检查 context
func longRunningTask(ctx context.Context) error {
    for i := 0; i < 100; i++ {
        // 每次迭代检查是否取消
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }

        // 执行工作
        if err := doStep(i); err != nil {
            return err
        }
    }
    return nil
}

// 将阻塞操作包装为 context 感知
func doWithContext(ctx context.Context, fn func() error) error {
    errCh := make(chan error, 1)
    go func() {
        errCh <- fn()
    }()

    select {
    case err := <-errCh:
        return err
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

---

## 六、Go 1.21+ context.WithoutCancel / AfterFunc

```go
// WithoutCancel: 创建不受父 context 取消影响的子 context
// 适用于：日志记录、审计等需要在请求取消后继续执行的操作
ctx := context.WithoutCancel(parentCtx)

// AfterFunc: context 取消时执行回调
stop := context.AfterFunc(ctx, func() {
    fmt.Println("context 被取消了，执行清理")
})
// stop() 可以取消回调注册

// Go 1.24+ context.WithCancelCause
ctx, cancel := context.WithCancelCause(parentCtx)
cancel(fmt.Errorf("自定义取消原因"))
// context.Cause(ctx) 返回自定义原因
```

---

## 七、思考与练习

### 🤔 思考题

1. 为什么 Context 是接口而非 struct？这样设计有什么好处？
2. `context.WithValue` 的查找效率是什么？多层嵌套时有什么性能问题？
3. 如果忘记调用 `cancel()`，会发生什么？资源泄漏的具体表现是什么？

### 💻 编码练习

```go
// 练习1：实现一个带超时的 HTTP 请求函数
// func FetchWithTimeout(url string, timeout time.Duration) ([]byte, error)

// 练习2：实现一个任务管理器
// 支持启动多个后台任务，通过 context 统一取消

// 练习3：实现请求链路追踪
// 在 context 中传递 traceID，每个函数打印日志时自动包含 traceID
```

---

## 八、关键要点总结

| 要点 | 描述 |
|------|------|
| 树形传播 | 父取消 → 子自动取消 |
| 第一个参数 | `func Foo(ctx context.Context, ...)` |
| defer cancel | 始终 defer 调用 cancel |
| WithValue | 只传请求范围的不可变值 |
| 自定义 key | 使用自定义类型避免冲突 |
| 不存 struct | 每次调用时传递 |
| 超时机制 | WithTimeout / WithDeadline |

---

---

## 导航

⬅️ 上一篇 [[03-sync包详解]] ｜ ➡️ 下一篇 [[05-并发设计模式]] ｜ 🏠 [[Golang README|Go 学习路线图]]
