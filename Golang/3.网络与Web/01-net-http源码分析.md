---
tags:
  - golang
  - 网络Web
  - net-http
  - Handler
  - ServeMux
aliases:
  - net-http源码分析
  - Go net/http
  - Go HTTP 服务器
phase: 2
---

# 01 - net/http 源码分析

> **学习目标**：理解 Go net/http 的架构设计、请求处理流程、连接管理机制。

> [!info] 🔗 关联知识
> - Handler 接口 → [[05-Struct与方法|接口与方法]]
> - HandlerFunc → [[02-控制流与函数|函数类型适配器]]
> - 一连接一协程 → [[01-Goroutine调度模型(GMP)]]
> - Context → [[04-Context机制|r.Context()]]
> - API 设计 → [[02-RESTful-API设计]]
> - 中间件 → [[03-中间件模式]]

---

## 一、net/http 架构概览

```
┌──────────────────────────────────────────────────┐
│                  net/http 包                      │
│                                                  │
│  ┌──────────┐   ┌──────────┐   ┌──────────────┐ │
│  │  Client  │   │  Server  │   │  Transport   │ │
│  │  请求发送  │   │  请求处理  │   │  连接管理     │ │
│  └──────────┘   └──────────┘   └──────────────┘ │
│                                                  │
│  ┌──────────┐   ┌──────────┐   ┌──────────────┐ │
│  │ Handler  │   │  Mux     │   │  Request/    │ │
│  │ 处理接口  │   │  路由器   │   │  Response    │ │
│  └──────────┘   └──────────┘   └──────────────┘ │
└──────────────────────────────────────────────────┘
```

---

## 二、Server 端核心

### 2.1 Handler 接口

```go
// Go HTTP 服务的核心抽象——极其简单
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}

// 任何实现了 ServeHTTP 的类型都是 Handler
type myHandler struct{}

func (h *myHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello, World!")
}

// HandlerFunc 适配器：让普通函数实现 Handler 接口
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) {
    f(w, r)
}

// 因此普通函数也可以直接当 Handler 用
http.Handle("/hello", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello!")
}))

// 简写
http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello!")
})
```

### 2.2 ServeMux（路由器）

```go
// DefaultServeMux 是默认路由器
mux := http.NewServeMux()

// 精确匹配
mux.HandleFunc("/api/users", usersHandler)

// 前缀匹配（注意尾部的 /）
mux.HandleFunc("/api/", apiHandler)

// Go 1.22+ 增强路由：支持方法和路径参数
mux.HandleFunc("GET /api/users/{id}", getUserHandler)
mux.HandleFunc("POST /api/users", createUserHandler)
mux.HandleFunc("DELETE /api/users/{id}", deleteUserHandler)

func getUserHandler(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")  // Go 1.22+ 获取路径参数
    fmt.Fprintf(w, "User ID: %s", id)
}
```

### 2.3 Server 启动流程

```go
// 方式1：使用默认 Server
http.ListenAndServe(":8080", nil)  // nil 使用 DefaultServeMux

// 方式2：自定义 Server（推荐）
server := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
    MaxHeaderBytes: 1 << 20,  // 1MB
}
server.ListenAndServe()
```

### 2.4 请求处理流程

```
客户端请求到达
        │
        ▼
┌─── Listener.Accept() ───┐
│    (接受 TCP 连接)        │
└──────────┬───────────────┘
           │
           ▼
┌─── go conn.serve() ─────┐  ← 每个连接一个 goroutine
│                          │
│  ┌── 解析 HTTP 请求 ──┐  │
│  │  readRequest()     │  │
│  └────────┬───────────┘  │
│           │              │
│  ┌────────▼───────────┐  │
│  │  路由匹配           │  │
│  │  mux.Handler(r)    │  │
│  └────────┬───────────┘  │
│           │              │
│  ┌────────▼───────────┐  │
│  │  调用 Handler       │  │
│  │  h.ServeHTTP(w, r) │  │
│  └────────┬───────────┘  │
│           │              │
│  ┌────────▼───────────┐  │
│  │  写入响应           │  │
│  │  w.Write / Flush   │  │
│  └────────────────────┘  │
│                          │
│  (Keep-Alive: 回到解析)   │
└──────────────────────────┘
```

---

## 三、Request 与 Response

### 3.1 Request 结构

```go
type Request struct {
    Method string        // GET, POST, PUT, DELETE, ...
    URL    *url.URL      // 解析后的 URL
    Header Header        // 请求头
    Body   io.ReadCloser // 请求体

    // 调用 ParseForm() 后可用
    Form     url.Values  // 查询参数 + 表单数据
    PostForm url.Values  // 仅表单数据

    ContentLength int64
    Host          string
    RemoteAddr    string    // 客户端地址
    RequestURI    string    // 原始请求 URI

    ctx context.Context  // 请求上下文
}

// 常用操作
func handler(w http.ResponseWriter, r *http.Request) {
    // 获取查询参数
    name := r.URL.Query().Get("name")

    // 获取路径参数 (Go 1.22+)
    id := r.PathValue("id")

    // 获取请求头
    auth := r.Header.Get("Authorization")

    // 读取请求体
    body, err := io.ReadAll(r.Body)
    defer r.Body.Close()

    // 解析 JSON 请求体
    var user User
    json.NewDecoder(r.Body).Decode(&user)

    // 获取 context
    ctx := r.Context()
}
```

### 3.2 ResponseWriter 接口

```go
type ResponseWriter interface {
    Header() Header           // 获取响应头（写入前修改）
    Write([]byte) (int, error) // 写入响应体
    WriteHeader(statusCode int) // 写入状态码
}

func handler(w http.ResponseWriter, r *http.Request) {
    // 设置响应头（必须在 Write 之前）
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("X-Custom-Header", "value")

    // 设置状态码（必须在 Write 之前，默认 200）
    w.WriteHeader(http.StatusCreated)  // 201

    // 写入响应体
    json.NewEncoder(w).Encode(map[string]string{
        "message": "created",
    })
}
```

---

## 四、Client 端

```go
// 默认客户端
resp, err := http.Get("https://api.example.com/users")
resp, err := http.Post(url, "application/json", bytes.NewReader(body))

// 自定义客户端（推荐）
client := &http.Client{
    Timeout: 10 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

// 构造请求
req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
req.Header.Set("Authorization", "Bearer token")

resp, err := client.Do(req)
if err != nil {
    return err
}
defer resp.Body.Close()

body, err := io.ReadAll(resp.Body)
```

---

## 五、连接管理 — Transport

```
Transport 连接池:

┌─────────────────────────────────┐
│           Transport             │
│                                 │
│  ┌───── 连接池 ──────────────┐  │
│  │ host1:443 → [conn1, conn2]│  │
│  │ host2:80  → [conn3]       │  │
│  │ host3:443 → [conn4, conn5]│  │
│  └───────────────────────────┘  │
│                                 │
│  MaxIdleConns: 100 (总连接数)    │
│  MaxIdleConnsPerHost: 2 (每主机) │
│  IdleConnTimeout: 90s           │
└─────────────────────────────────┘
```

> ⚠️ **常见错误**：不关闭 `resp.Body` 会导致连接无法复用，最终连接池耗尽。

---

## 六、思考与练习

### 💻 编码练习

```go
// 练习1：用 net/http 手写一个 RESTful API 服务
// - GET /api/users → 列表
// - GET /api/users/{id} → 详情
// - POST /api/users → 创建
// - PUT /api/users/{id} → 更新
// - DELETE /api/users/{id} → 删除
// 使用内存存储，返回 JSON

// 练习2：实现一个带连接池的 HTTP 客户端
// 发起 100 个并发请求，观察连接复用情况
```

---

## 七、关键要点总结

| 要点 | 描述 |
|------|------|
| Handler 接口 | 只有一个方法 `ServeHTTP(w, r)` |
| HandlerFunc | 适配器，让函数实现 Handler |
| ServeMux | 路由器，Go 1.22+ 支持方法和路径参数 |
| 一连接一协程 | 每个连接一个 goroutine |
| Transport | 连接池管理，连接复用 |
| 关闭 Body | `defer resp.Body.Close()` 避免泄漏 |

---

## 八、面试高频考点

**Q1: Go HTTP 服务的并发模型是什么？**

**A**: 一连接一协程。`http.Server.Serve()` 在主 goroutine accept 连接，每个连接启动一个新 goroutine 处理。goroutine 初始栈仅 2-8 KB，可以轻松支撑百万级并发连接。

**Q2: `http.Handler` 接口只有一个方法，为什么这样设计？**

**A**: 单方法接口（`ServeHTTP(w, r)`）是 Go 的设计哲学——接口越小越灵活。配合 `http.HandlerFunc` 适配器，任何函数都能成为 Handler；配合中间件模式，可以灵活组合行为。

**Q3: Go 1.22 的路由增强了什么？**

**A**: 原生 ServeMux 支持 HTTP 方法匹配和路径参数：`mux.HandleFunc("GET /users/{id}", handler)`，`r.PathValue("id")` 取参数。简单场景不再需要 chi/gorilla 等第三方路由器。

**Q4: 不关闭 `resp.Body` 会怎样？**

**A**: 连接无法归还连接池，最终连接池耗尽，新请求会阻塞或报错。正确做法：`defer resp.Body.Close()`。即使不读 body 也要关闭（或用 `io.Copy(io.Discard, resp.Body)` 排空）。

**Q5: 如何实现 HTTP 请求超时控制？**

**A**: 多层超时：① Server 端：`http.Server{ReadTimeout, WriteTimeout}` ② Client 端：`http.Client{Timeout}` 或 `context.WithTimeout` ③ Handler 内：`r.Context()` 自带请求截止时间。推荐用 context 控制，可传播到下游调用。

---

## 导航

⬅️ 上一章 [[05-并发设计模式|并发编程]] ｜ ➡️ 下一篇 [[02-RESTful-API设计]] ｜ 🏠 [[Golang README|Go 学习路线图]]
