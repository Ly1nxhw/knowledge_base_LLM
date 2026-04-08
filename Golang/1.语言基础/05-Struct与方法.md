---
tags:
  - golang
  - 语言基础
  - struct
  - 方法
  - 组合
  - 接口
aliases:
  - Struct与方法
  - Go Struct
  - Go 方法
  - Go 组合模式
phase: 1
---

# 05 - Struct 与方法

> **学习目标**：掌握 Go 中 struct 的定义、组合、嵌入，以及方法和接收者的使用，理解 Go 面向对象的设计思想。

> [!info] 🔗 关联知识
> - 接口底层 → [[02-接口底层实现]]
> - Handler 接口 → [[01-net-http源码分析|http.Handler]]
> - 类型定义 → [[01-类型系统与变量|类型定义与别名]]
> - Functional Options → [[02-控制流与函数|闭包与高阶函数]]
> - JSON 标签 → [[02-RESTful-API设计|JSON 响应格式]]
> - GORM 模型 → [[04-数据库交互(GORM)|GORM 模型定义]]

---

## 一、Struct 基础

### 1.1 定义与初始化

```go
// 定义
type User struct {
    ID        int
    Name      string
    Email     string
    Age       int
    CreatedAt time.Time
}

// 初始化方式
// 方式1：字段名初始化（推荐，顺序无关）
u1 := User{
    Name:  "Alice",
    Email: "alice@example.com",
    Age:   25,
}

// 方式2：顺序初始化（不推荐，新增字段会破坏）
u2 := User{0, "Bob", "bob@example.com", 30, time.Now()}

// 方式3：零值初始化
var u3 User  // 所有字段为零值

// 方式4：new（返回指针）
u4 := new(User)         // *User，所有字段为零值
u5 := &User{Name: "Eve"}  // *User，常用写法
```

### 1.2 字段标签（Struct Tags）

```go
type User struct {
    ID        int       `json:"id" db:"user_id"`
    Name      string    `json:"name" validate:"required,min=2"`
    Email     string    `json:"email" validate:"required,email"`
    Password  string    `json:"-"`  // JSON 序列化时忽略
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// 通过反射读取标签
field, _ := reflect.TypeOf(User{}).FieldByName("Name")
fmt.Println(field.Tag.Get("json"))      // "name"
fmt.Println(field.Tag.Get("validate"))  // "required,min=2"
```

**常用标签**：
| 标签 | 用途 | 示例 |
|------|------|------|
| `json` | JSON 序列化/反序列化 | `json:"name,omitempty"` |
| `db` | 数据库字段映射 | `db:"user_id"` |
| `yaml` | YAML 文件解析 | `yaml:"name"` |
| `validate` | 数据验证 | `validate:"required,email"` |
| `form` | 表单绑定 | `form:"username"` |

### 1.3 访问控制

```go
// Go 使用首字母大小写控制可见性（非 public/private 关键字）
type User struct {
    Name  string  // 首字母大写：导出（公开），包外可访问
    email string  // 首字母小写：未导出（私有），仅包内可访问
}

// 这个规则适用于所有标识符：类型名、函数名、变量名、方法名、字段名
```

---

## 二、方法（Method）

### 2.1 方法定义

```go
// 方法 = 带有接收者（receiver）的函数
type Rectangle struct {
    Width, Height float64
}

// 值接收者
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// 指针接收者
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor   // 可以修改接收者
    r.Height *= factor
}
```

### 2.2 值接收者 vs 指针接收者

| 特性 | 值接收者 `(r T)` | 指针接收者 `(r *T)` |
|------|------------------|---------------------|
| 修改原始值 | ❌ 操作副本 | ✅ 可修改 |
| 调用时复制 | 复制整个值 | 只复制指针(8字节) |
| nil 接收者 | 不可能 | 可能（需处理） |
| 接口实现 | T 和 *T 都实现 | 只有 *T 实现 |

```go
r := Rectangle{Width: 10, Height: 5}

// Go 自动取地址/解引用
r.Scale(2)    // 等价于 (&r).Scale(2)，Go 会自动取地址
fmt.Println(r.Area())  // 100

p := &Rectangle{Width: 3, Height: 4}
p.Area()  // 等价于 (*p).Area()，Go 会自动解引用
```

**选择指南**：

```go
// 使用指针接收者（*T）当：
// 1. 需要修改接收者的值
// 2. 接收者是大 struct（避免复制成本）
// 3. 该类型的其他方法已经用了指针接收者（保持一致性）

// 使用值接收者（T）当：
// 1. 小 struct（如 time.Time、Point）
// 2. 不需要修改接收者
// 3. 值语义更自然（如坐标、颜色等不可变概念）
```

### 2.3 nil 接收者

```go
type IntList struct {
    Value int
    Next  *IntList
}

// nil 指针接收者是合法的
func (l *IntList) Len() int {
    if l == nil {
        return 0
    }
    return 1 + l.Next.Len()
}

var list *IntList  // nil
fmt.Println(list.Len())  // 0（不会 panic）
```

---

## 三、Struct 嵌入（Embedding）

### 3.1 匿名字段（嵌入）

```go
// Go 没有继承，使用组合（Composition over Inheritance）
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " makes a sound"
}

type Dog struct {
    Animal    // 嵌入 Animal（匿名字段）
    Breed string
}

dog := Dog{
    Animal: Animal{Name: "Buddy"},
    Breed:  "Golden Retriever",
}

// 嵌入类型的字段和方法被 "提升"（promoted）
fmt.Println(dog.Name)     // 等价于 dog.Animal.Name
fmt.Println(dog.Speak())  // 等价于 dog.Animal.Speak()
fmt.Println(dog.Breed)
```

### 3.2 方法覆盖（Override）

```go
// Dog 可以定义自己的 Speak 方法，"覆盖" Animal 的
func (d Dog) Speak() string {
    return d.Name + " barks: Woof!"
}

fmt.Println(dog.Speak())         // "Buddy barks: Woof!"
fmt.Println(dog.Animal.Speak())  // "Buddy makes a sound"（仍可访问原始方法）
```

### 3.3 多层嵌入与歧义

```go
type A struct{ Name string }
type B struct{ Name string }

type C struct {
    A
    B
}

c := C{}
// c.Name  // ❌ 编译错误：ambiguous selector Name
c.A.Name = "from A"  // ✅ 显式指定
c.B.Name = "from B"  // ✅ 显式指定
```

### 3.4 接口嵌入

```go
// 嵌入接口类型也是常见模式
type ReadWriter struct {
    io.Reader  // 嵌入接口
    io.Writer  // 嵌入接口
}

// 现在 ReadWriter 拥有 Read 和 Write 方法
// 但需要在初始化时提供具体实现
rw := ReadWriter{
    Reader: strings.NewReader("hello"),
    Writer: os.Stdout,
}
```

---

## 四、构造函数模式

Go 没有构造函数语法，使用 **工厂函数** 模式。

### 4.1 基本构造函数

```go
func NewUser(name, email string) *User {
    return &User{
        Name:      name,
        Email:     email,
        CreatedAt: time.Now(),
    }
}

// 带验证的构造函数
func NewUser(name, email string) (*User, error) {
    if name == "" {
        return nil, errors.New("name is required")
    }
    if !isValidEmail(email) {
        return nil, fmt.Errorf("invalid email: %s", email)
    }
    return &User{
        Name:      name,
        Email:     email,
        CreatedAt: time.Now(),
    }, nil
}
```

### 4.2 Functional Options 模式

```go
type Server struct {
    host    string
    port    int
    timeout time.Duration
    maxConn int
    tls     bool
}

type ServerOption func(*Server)

func WithPort(port int) ServerOption {
    return func(s *Server) { s.port = port }
}

func WithTimeout(d time.Duration) ServerOption {
    return func(s *Server) { s.timeout = d }
}

func WithTLS(enable bool) ServerOption {
    return func(s *Server) { s.tls = enable }
}

func WithMaxConn(n int) ServerOption {
    return func(s *Server) { s.maxConn = n }
}

func NewServer(host string, opts ...ServerOption) *Server {
    s := &Server{
        host:    host,
        port:    8080,           // 默认值
        timeout: 30 * time.Second,
        maxConn: 100,
        tls:     false,
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// 使用：灵活、可扩展、自文档化
server := NewServer("localhost",
    WithPort(9090),
    WithTimeout(60*time.Second),
    WithTLS(true),
)
```

### 4.3 Builder 模式

```go
type QueryBuilder struct {
    table      string
    conditions []string
    orderBy    string
    limit      int
}

func NewQuery(table string) *QueryBuilder {
    return &QueryBuilder{table: table}
}

func (q *QueryBuilder) Where(condition string) *QueryBuilder {
    q.conditions = append(q.conditions, condition)
    return q  // 返回自身，支持链式调用
}

func (q *QueryBuilder) OrderBy(field string) *QueryBuilder {
    q.orderBy = field
    return q
}

func (q *QueryBuilder) Limit(n int) *QueryBuilder {
    q.limit = n
    return q
}

func (q *QueryBuilder) Build() string {
    query := fmt.Sprintf("SELECT * FROM %s", q.table)
    if len(q.conditions) > 0 {
        query += " WHERE " + strings.Join(q.conditions, " AND ")
    }
    if q.orderBy != "" {
        query += " ORDER BY " + q.orderBy
    }
    if q.limit > 0 {
        query += fmt.Sprintf(" LIMIT %d", q.limit)
    }
    return query
}

// 使用
sql := NewQuery("users").
    Where("age > 18").
    Where("active = true").
    OrderBy("name").
    Limit(10).
    Build()
```

---

## 五、Struct 比较与复制

### 5.1 比较

```go
// struct 可比较的条件：所有字段都是可比较类型
type Point struct{ X, Y int }
p1 := Point{1, 2}
p2 := Point{1, 2}
fmt.Println(p1 == p2)  // true

// 包含不可比较字段（slice, map, func）的 struct 不能用 == 比较
type Config struct {
    Tags []string  // slice 不可比较
}
// c1 == c2  // ❌ 编译错误

// 使用 reflect.DeepEqual 进行深度比较
fmt.Println(reflect.DeepEqual(c1, c2))
```

### 5.2 复制

```go
// struct 是值类型，赋值就是复制
p1 := Point{1, 2}
p2 := p1       // 完整复制
p2.X = 100
fmt.Println(p1.X)  // 1（不受影响）

// ⚠️ 浅复制：如果 struct 包含指针/slice/map，复制后共享底层数据
type User struct {
    Name  string
    Tags  []string  // slice 字段
}

u1 := User{Name: "Alice", Tags: []string{"admin"}}
u2 := u1                 // 浅复制
u2.Tags[0] = "user"      // ⚠️ u1.Tags 也被修改了！

// 深复制需要手动处理
u2 := User{
    Name: u1.Name,
    Tags: make([]string, len(u1.Tags)),
}
copy(u2.Tags, u1.Tags)
```

---

## 六、Go 的组合 vs 面向对象

```
传统 OOP（Java/C++）          Go 的方式
┌─────────────────┐          ┌──────────────────┐
│   Inheritance    │          │   Composition    │
│   class Dog      │          │   type Dog struct │
│   extends Animal │          │       Animal     │
│                  │          │   }              │
└─────────────────┘          └──────────────────┘

│   Polymorphism   │          │   Interfaces     │
│   virtual method │          │   implicit impl  │
│                  │          │                  │

│   Encapsulation  │          │   Exported /     │
│   public/private │          │   unexported     │
│                  │          │                  │
```

> 💡 **Go 哲学**："Accept interfaces, return structs"（接受接口，返回结构体）。这是 Go 中最重要的设计原则之一。

---

## 七、思考与练习

### 🤔 思考题

1. 为什么 Go 选择组合而非继承？组合模式有什么局限性？
2. 什么时候应该使用匿名嵌入，什么时候应该使用命名字段？
3. Functional Options vs Builder vs Config Struct，各自的适用场景是什么？

### 💻 编码练习

```go
// 练习1：设计一个图形系统
// 定义 Shape 接口（Area, Perimeter 方法）
// 实现 Circle, Rectangle, Triangle
// 编写 PrintShapeInfo 函数（接受 Shape 接口）

// 练习2：使用组合模式设计一个日志系统
// Logger 嵌入 io.Writer
// 支持 WithPrefix, WithTimestamp 等装饰器

// 练习3：实现一个链式调用的 HTTP Request Builder
// request.New("https://api.example.com").
//     Method("POST").
//     Header("Content-Type", "application/json").
//     Body(data).
//     Timeout(5 * time.Second).
//     Do()
```

---

## 八、关键要点总结

| 要点 | 描述 |
|------|------|
| 值类型 | struct 赋值/传参会复制所有字段 |
| 导出规则 | 首字母大写 = 公开，小写 = 私有 |
| 值/指针接收者 | 大 struct 或需修改用指针，小/不可变用值 |
| 嵌入 | 组合替代继承，方法/字段自动提升 |
| 构造函数 | 工厂函数模式：`NewXxx()` |
| Functional Options | 灵活的可选参数配置模式 |
| 标签 | `json`/`db`/`validate` 等元信息 |

---

---

## 导航

⬅️ 上一篇 [[04-Slice与Map底层原理]] ｜ ➡️ 下一章 [[01-Goroutine调度模型(GMP)|并发编程]] ｜ 🏠 [[Golang README|Go 学习路线图]]

