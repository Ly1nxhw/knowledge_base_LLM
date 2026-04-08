---
tags:
  - golang
  - 语言基础
  - testing
  - benchmark
  - 测试
aliases:
  - 单元测试与Benchmark
  - Go 测试
  - Go Testing
  - Go Benchmark
  - 表驱动测试
phase: 1
---

# 07 - 单元测试与 Benchmark

> **学习目标**：掌握 Go 内置测试框架 `testing` 包的使用，学会表驱动测试、子测试、基准测试和覆盖率分析。

> [!info] 🔗 关联知识
> - 错误处理 → [[03-错误处理|errors.Is/As 的测试]]
> - 并发测试 → [[03-sync包详解|race detector]]
> - 性能调优 → [[05-性能优化与Profiling|benchmark → pprof]]
> - HTTP 测试 → [[01-net-http源码分析|httptest]]
> - 泛型工具测试 → [[06-泛型(Generics)|泛型函数测试]]

---

## 一、Go 测试哲学

Go 不使用第三方测试框架（JUnit、pytest 之类），而是内置了一套极简的测试工具链：

```
go test ./...        ← 一条命令跑所有测试
go test -v ./...     ← 显示详细输出
go test -run TestXxx ← 只跑匹配的测试
go test -cover       ← 覆盖率
go test -bench .     ← 基准测试
go test -race        ← 竞态检测
```

**文件命名约定**：
```
math.go          ← 源代码
math_test.go     ← 测试代码（必须以 _test.go 结尾）
```

---

## 二、编写单元测试

### 2.1 基本结构

```go
// math.go
package math

func Add(a, b int) int {
    return a + b
}

func Divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

```go
// math_test.go
package math

import "testing"

// 测试函数必须以 Test 开头，参数是 *testing.T
func TestAdd(t *testing.T) {
    got := Add(2, 3)
    want := 5
    if got != want {
        t.Errorf("Add(2, 3) = %d, want %d", got, want)
    }
}

func TestDivide(t *testing.T) {
    got, err := Divide(10, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if got != 5.0 {
        t.Errorf("Divide(10, 2) = %f, want 5.0", got)
    }
}

func TestDivideByZero(t *testing.T) {
    _, err := Divide(10, 0)
    if err == nil {
        t.Error("expected error for division by zero, got nil")
    }
}
```

### 2.2 t.Error vs t.Fatal

```go
t.Error("msg")   // 标记失败，但继续执行后续代码
t.Errorf("format", args) // 同上，带格式化

t.Fatal("msg")   // 标记失败，立即停止当前测试函数
t.Fatalf("format", args) // 同上，带格式化

// 经验法则：
// - 前置条件不满足 → Fatal（后续测试无意义）
// - 断言结果不符合预期 → Error（可以继续检查其他断言）
```

---

## 三、表驱动测试（Go 社区标准模式）

一个测试函数覆盖多种输入，避免复制粘贴。这是 Go 社区**最核心**的测试模式。

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive", 2, 3, 5},
        {"negative", -1, -2, -3},
        {"zero", 0, 0, 0},
        {"mixed", -1, 5, 4},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got := Add(tc.a, tc.b)
            if got != tc.expected {
                t.Errorf("Add(%d, %d) = %d, want %d",
                    tc.a, tc.b, got, tc.expected)
            }
        })
    }
}
```

```bash
# 运行输出：
=== RUN   TestAdd
=== RUN   TestAdd/positive
=== RUN   TestAdd/negative
=== RUN   TestAdd/zero
=== RUN   TestAdd/mixed
--- PASS: TestAdd (0.00s)

# 只跑某个子测试：
go test -run TestAdd/negative
```

### 错误场景的表驱动测试

```go
func TestDivide(t *testing.T) {
    tests := []struct {
        name    string
        a, b    float64
        want    float64
        wantErr bool
    }{
        {"normal", 10, 2, 5.0, false},
        {"divide by zero", 10, 0, 0, true},
        {"negative", -10, 2, -5.0, false},
        {"fraction", 1, 3, 0.333333, false},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got, err := Divide(tc.a, tc.b)
            if tc.wantErr {
                if err == nil {
                    t.Fatal("expected error, got nil")
                }
                return
            }
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if math.Abs(got-tc.want) > 0.001 {
                t.Errorf("Divide(%g, %g) = %g, want %g",
                    tc.a, tc.b, got, tc.want)
            }
        })
    }
}
```

---

## 四、子测试与 TestMain

### 4.1 子测试 (Subtests)

```go
func TestUser(t *testing.T) {
    // 前置设置（所有子测试共享）
    db := setupTestDB(t)
    defer db.Close()

    t.Run("Create", func(t *testing.T) {
        // ...
    })

    t.Run("FindByID", func(t *testing.T) {
        // ...
    })

    t.Run("Delete", func(t *testing.T) {
        // ...
    })
}
```

### 4.2 TestMain（全局 setup/teardown）

```go
func TestMain(m *testing.M) {
    // 全局前置操作
    pool := setupDockerDB()

    // 运行所有测试
    code := m.Run()

    // 全局清理
    pool.Purge()

    os.Exit(code)
}
```

---

## 五、HTTP 测试 (httptest)

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGetUser(t *testing.T) {
    // 创建请求
    req := httptest.NewRequest("GET", "/api/users/1", nil)
    req.Header.Set("Authorization", "Bearer test-token")

    // 创建响应记录器
    w := httptest.NewRecorder()

    // 调用 handler
    handler := NewUserHandler(mockUserService)
    handler.ServeHTTP(w, req)

    // 断言
    if w.Code != http.StatusOK {
        t.Errorf("status = %d, want 200", w.Code)
    }

    var user User
    json.NewDecoder(w.Body).Decode(&user)
    if user.Name != "Alice" {
        t.Errorf("name = %q, want %q", user.Name, "Alice")
    }
}

// 模拟外部 HTTP 服务
func TestExternalAPI(t *testing.T) {
    // 启动一个假的 HTTP 服务器
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte(`{"status": "ok"}`))
    }))
    defer server.Close()

    // 用 server.URL 替代真实的 API 地址
    client := NewClient(server.URL)
    result, err := client.HealthCheck()
    // 断言...
}
```

---

## 六、基准测试 (Benchmark)

### 6.1 编写基准测试

```go
// 基准测试函数以 Benchmark 开头，参数是 *testing.B
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ { // b.N 由框架自动调整
        Add(2, 3)
    }
}

// 对比不同实现的性能
func BenchmarkConcatString(b *testing.B) {
    b.Run("Plus", func(b *testing.B) {
        s := ""
        for i := 0; i < b.N; i++ {
            s += "a"
        }
    })

    b.Run("Builder", func(b *testing.B) {
        var sb strings.Builder
        for i := 0; i < b.N; i++ {
            sb.WriteString("a")
        }
    })

    b.Run("Buffer", func(b *testing.B) {
        var buf bytes.Buffer
        for i := 0; i < b.N; i++ {
            buf.WriteString("a")
        }
    })
}
```

### 6.2 运行与分析

```bash
# 运行基准测试
go test -bench . -benchmem

# 输出示例：
# BenchmarkConcatString/Plus-8        1000    1523040 ns/op   530274 B/op   999 allocs/op
# BenchmarkConcatString/Builder-8  5000000       247 ns/op      120 B/op     3 allocs/op
# BenchmarkConcatString/Buffer-8   3000000       301 ns/op      144 B/op     4 allocs/op

# 各列含义：
# -8           → 使用 8 核
# 5000000      → 运行了 500 万次
# 247 ns/op    → 每次操作 247 纳秒
# 120 B/op     → 每次操作分配 120 字节
# 3 allocs/op  → 每次操作 3 次内存分配
```

### 6.3 避免编译器优化干扰

```go
// ❌ 可能被编译器优化掉（结果没有被使用）
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3) // 编译器可能发现返回值没用，直接跳过
    }
}

// ✅ 把结果赋给包级变量，防止优化
var result int

func BenchmarkGood(b *testing.B) {
    var r int
    for i := 0; i < b.N; i++ {
        r = Add(2, 3)
    }
    result = r
}
```

---

## 七、测试辅助工具

### 7.1 t.Helper()

```go
// 自定义断言函数
func assertEqual[T comparable](t *testing.T, got, want T) {
    t.Helper() // 标记为辅助函数，报错时显示调用者的行号
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}

func TestSomething(t *testing.T) {
    assertEqual(t, Add(1, 2), 3)  // 失败时指向这一行，而不是 assertEqual 内部
}
```

### 7.2 t.Cleanup()

```go
func TestWithTempFile(t *testing.T) {
    f, err := os.CreateTemp("", "test-*")
    if err != nil {
        t.Fatal(err)
    }
    t.Cleanup(func() {
        os.Remove(f.Name()) // 测试结束后自动清理
    })
    // 使用 f ...
}
```

### 7.3 t.Parallel()

```go
func TestParallel(t *testing.T) {
    tests := []struct{ name string; input int }{
        {"case1", 1},
        {"case2", 2},
        {"case3", 3},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            t.Parallel() // 这个子测试将与其他 Parallel 的子测试并行运行
            // 测试逻辑...
        })
    }
}
```

---

## 八、覆盖率与竞态检测

```bash
# 查看覆盖率
go test -cover ./...
# ok   mypackage  0.005s  coverage: 85.2% of statements

# 生成覆盖率报告（HTML 可视化）
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 竞态检测（并发测试必须加！）
go test -race ./...
```

---

## 九、关键要点总结

| 要点 | 描述 |
|------|------|
| 文件命名 | `*_test.go`，与源码同包 |
| 表驱动测试 | Go 社区标准模式，一个函数覆盖全部用例 |
| t.Run | 子测试，可独立运行，有层级结构 |
| httptest | 不启动真实服务器即可测试 HTTP Handler |
| Benchmark | `b.N` 自动调整，`-benchmem` 看内存 |
| -race | 并发代码必须加竞态检测 |
| -cover | 覆盖率分析，生成 HTML 报告 |

---

## 导航

⬅️ 上一篇 [[06-泛型(Generics)]] ｜ ➡️ 下一篇 [[08-JSON与序列化]] ｜ 🏠 [[Golang README|Go 学习路线图]]
