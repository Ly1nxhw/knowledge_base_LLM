---
tags:
  - golang
  - 语言基础
  - JSON
  - 序列化
  - encoding
aliases:
  - JSON与序列化
  - Go JSON
  - Go 序列化
  - struct tag
phase: 1
---

# 08 - JSON 与序列化

> **学习目标**：掌握 Go `encoding/json` 包的使用、struct tag 规则、自定义编解码和性能优化。

> [!info] 🔗 关联知识
> - 结构体定义 → [[05-Struct与方法|struct 标签]]
> - HTTP 响应 → [[01-net-http源码分析|json.NewEncoder]]
> - REST API → [[02-RESTful-API设计|请求/响应体]]
> - 泛型 API 封装 → [[06-泛型(Generics)|ApiResponse]]
> - 接口与多态 → [[02-接口底层实现|动态 JSON]]

---

## 一、基础编解码

### 1.1 序列化（Go struct → JSON string）

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age"`
}

user := User{ID: 1, Name: "Alice", Email: "alice@test.com", Age: 25}

// 方式1：json.Marshal（返回 []byte）
data, err := json.Marshal(user)
fmt.Println(string(data))
// {"id":1,"name":"Alice","email":"alice@test.com","age":25}

// 方式2：带缩进的格式化输出
data, err := json.MarshalIndent(user, "", "  ")

// 方式3：直接写入 io.Writer（HTTP 响应常用）
json.NewEncoder(w).Encode(user)
```

### 1.2 反序列化（JSON string → Go struct）

```go
jsonStr := `{"id":1,"name":"Alice","email":"alice@test.com","age":25}`

var user User
err := json.Unmarshal([]byte(jsonStr), &user)
// user.Name == "Alice"

// 从 io.Reader 读取（HTTP 请求体常用）
json.NewDecoder(r.Body).Decode(&user)
```

---

## 二、Struct Tag 详解

Struct tag 是 Go 结构体字段后面的反引号字符串，它控制 JSON 编解码的行为。

### 2.1 常用 Tag

```go
type User struct {
    // 基本重命名：Go 字段名 → JSON key 名
    ID   int    `json:"id"`
    Name string `json:"name"`

    // omitempty：零值时省略该字段
    Age     int    `json:"age,omitempty"`     // age=0 时不输出
    Address string `json:"address,omitempty"` // address="" 时不输出
    
    // -：完全忽略该字段（不参与序列化和反序列化）
    Password string `json:"-"`
    
    // string：数字/布尔以字符串形式输出
    Balance float64 `json:"balance,string"` // 输出 "100.5" 而非 100.5
}
```

### 2.2 零值与 omitempty 的陷阱

```go
type Config struct {
    Debug   bool `json:"debug,omitempty"`   // ⚠️ false 是零值，会被省略！
    Port    int  `json:"port,omitempty"`    // ⚠️ 0 是零值，会被省略！
    Timeout int  `json:"timeout,omitempty"` // ⚠️ 0 被省略
}

// 问题：用户明确传了 debug=false 或 port=0，你区分不了是"没传"还是"传了零值" 

// 解决方案：使用指针
type Config struct {
    Debug   *bool `json:"debug,omitempty"`   // nil=没传, false=明确传了 false
    Port    *int  `json:"port,omitempty"`    // nil=没传, 0=明确传了 0
    Timeout *int  `json:"timeout,omitempty"`
}
```

---

## 三、嵌套与复杂结构

### 3.1 嵌套结构体

```go
type Address struct {
    City    string `json:"city"`
    Country string `json:"country"`
}

type User struct {
    Name    string  `json:"name"`
    Address Address `json:"address"` // 嵌套对象
}

// JSON:
// {"name":"Alice","address":{"city":"Beijing","country":"CN"}}
```

### 3.2 匿名嵌入（字段提升）

```go
type User struct {
    Name string `json:"name"`
    Address       // 匿名嵌入：Address 的字段直接提升到 User
}

// JSON（Address 的字段被"拍平"）:
// {"name":"Alice","city":"Beijing","country":"CN"}
```

### 3.3 Slice 和 Map

```go
type Response struct {
    Users  []User            `json:"users"`       // JSON 数组
    Errors []string          `json:"errors"`      // 字符串数组
    Meta   map[string]string `json:"meta"`        // JSON 对象
    Tags   map[string]int    `json:"tags"`
}

// nil slice → 输出 null
// 空 slice []User{} → 输出 []
// ⚠️ 前端通常期望 []，不是 null
```

---

## 四、动态 JSON（未知结构）

### 4.1 map[string]interface{}

```go
// 当你不知道 JSON 结构时
var result map[string]interface{}
json.Unmarshal(data, &result)

name := result["name"].(string)        // 需要类型断言
age := int(result["age"].(float64))    // ⚠️ JSON 数字默认是 float64
```

### 4.2 json.RawMessage（延迟解析）

```go
// 部分解析：先解析外层，再根据类型解析内层
type Event struct {
    Type    string          `json:"type"`
    Payload json.RawMessage `json:"payload"` // 先不解析
}

var event Event
json.Unmarshal(data, &event)

switch event.Type {
case "user_created":
    var user User
    json.Unmarshal(event.Payload, &user)
case "order_placed":
    var order Order
    json.Unmarshal(event.Payload, &order)
}
```

---

## 五、自定义编解码

### 5.1 实现 Marshaler/Unmarshaler 接口

```go
// 场景：时间格式自定义
type DateTime struct {
    time.Time
}

// 自定义序列化
func (d DateTime) MarshalJSON() ([]byte, error) {
    formatted := d.Time.Format("2006-01-02 15:04:05")
    return json.Marshal(formatted) // 包装为 JSON 字符串
}

// 自定义反序列化
func (d *DateTime) UnmarshalJSON(data []byte) error {
    var s string
    if err := json.Unmarshal(data, &s); err != nil {
        return err
    }
    t, err := time.Parse("2006-01-02 15:04:05", s)
    if err != nil {
        return err
    }
    d.Time = t
    return nil
}

type Event struct {
    Name      string   `json:"name"`
    CreatedAt DateTime `json:"created_at"`
}

// 输出: {"name":"test","created_at":"2026-04-07 15:30:00"}
// 而不是 Go 默认的 RFC3339 格式
```

### 5.2 枚举值的 JSON 映射

```go
type Status int

const (
    StatusPending  Status = iota // 0
    StatusActive                 // 1
    StatusInactive               // 2
)

var statusNames = map[Status]string{
    StatusPending:  "pending",
    StatusActive:   "active",
    StatusInactive: "inactive",
}

func (s Status) MarshalJSON() ([]byte, error) {
    return json.Marshal(statusNames[s])
}

func (s *Status) UnmarshalJSON(data []byte) error {
    var name string
    if err := json.Unmarshal(data, &name); err != nil {
        return err
    }
    for k, v := range statusNames {
        if v == name {
            *s = k
            return nil
        }
    }
    return fmt.Errorf("unknown status: %s", name)
}

// {"status":"active"} ←→ Status(1)
```

---

## 六、性能优化

```go
// 1. 用 json.NewEncoder/Decoder 替代 Marshal/Unmarshal
//    避免中间 []byte 分配

// ❌
data, _ := json.Marshal(user)
w.Write(data)

// ✅
json.NewEncoder(w).Encode(user)

// 2. 高性能场景使用第三方库
// - jsoniter (https://github.com/json-iterator/go) → 兼容标准库 API
// - sonic (https://github.com/bytedance/sonic) → 字节跳动出品，SIMD 加速

import jsoniter "github.com/json-iterator/go"
var json = jsoniter.ConfigCompatibleWithStandardLibrary
// 之后 json.Marshal / json.Unmarshal 自动加速

// 3. 避免 map[string]interface{}
// 性能远不如定义具体 struct
```

---

## 七、关键要点总结

| 要点 | 描述 |
|------|------|
| `json:"name"` | struct tag 控制 JSON key 名 |
| `omitempty` | 零值时省略字段 |
| `json:"-"` | 完全忽略字段 |
| 指针 + omitempty | 区分"没传"和"传了零值" |
| json.RawMessage | 延迟解析、动态类型 |
| MarshalJSON/UnmarshalJSON | 自定义编解码逻辑 |
| Encoder/Decoder | 流式处理，避免 []byte 中间分配 |

---

## 导航

⬅️ 上一篇 [[07-单元测试与Benchmark]] ｜ 🏠 [[Golang README|Go 学习路线图]]
