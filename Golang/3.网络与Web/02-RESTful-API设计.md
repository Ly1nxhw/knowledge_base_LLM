---
tags:
  - golang
  - 网络Web
  - REST
  - API
  - JSON
aliases:
  - RESTful-API设计
  - Go REST API
  - RESTful 设计
phase: 2
---

# 02 - RESTful API 设计

> **学习目标**：掌握 RESTful API 设计原则、HTTP 语义、状态码规范，能够设计符合行业标准的 API。

> [!info] 🔗 关联知识
> - net/http 基础 → [[01-net-http源码分析]]
> - 中间件 → [[03-中间件模式]]
> - JSON 与 Struct → [[05-Struct与方法|JSON 标签]]
> - 错误响应 → [[03-错误处理|错误类型设计]]
> - 认证 → [[05-认证与安全|JWT]]
> - 数据库 → [[04-数据库交互(GORM)]]

---

## 一、REST 核心原则

| 原则 | 描述 |
|------|------|
| 资源导向 | URL 表示资源（名词），不是动作（动词） |
| HTTP 方法语义 | GET/POST/PUT/DELETE 对应 CRUD |
| 无状态 | 每个请求包含所有必要信息 |
| 统一接口 | 一致的 URL 模式和响应格式 |

### 1.1 URL 设计

```
✅ 好的设计:
GET    /api/v1/users          → 获取用户列表
GET    /api/v1/users/123      → 获取用户详情
POST   /api/v1/users          → 创建用户
PUT    /api/v1/users/123      → 更新用户（全量）
PATCH  /api/v1/users/123      → 更新用户（部分）
DELETE /api/v1/users/123      → 删除用户

GET    /api/v1/users/123/orders       → 用户的订单列表
GET    /api/v1/users/123/orders/456   → 用户的某个订单

❌ 避免:
GET /api/getUsers
POST /api/createUser
GET /api/deleteUser?id=123
```

### 1.2 统一响应格式

```go
// 成功响应
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

// 列表响应（带分页）
type ListResponse struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
    Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    Page      int `json:"page"`
    PageSize  int `json:"page_size"`
    Total     int `json:"total"`
    TotalPage int `json:"total_page"`
}

// 错误响应
type ErrorResponse struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Error   string `json:"error,omitempty"`
}
```

### 1.3 HTTP 状态码

| 状态码 | 含义 | 使用场景 |
|--------|------|----------|
| 200 OK | 成功 | GET、PUT、PATCH 成功 |
| 201 Created | 资源已创建 | POST 创建成功 |
| 204 No Content | 无内容 | DELETE 成功 |
| 400 Bad Request | 请求错误 | 参数校验失败 |
| 401 Unauthorized | 未认证 | 缺少/无效 token |
| 403 Forbidden | 无权限 | 认证通过但无权访问 |
| 404 Not Found | 资源不存在 | ID 不存在 |
| 409 Conflict | 冲突 | 唯一约束冲突 |
| 422 Unprocessable | 无法处理 | 语义错误 |
| 500 Internal Error | 服务器错误 | 未预期的错误 |

---

## 二、Go 实现 RESTful API

### 2.1 项目结构

```
api-server/
├── main.go              # 入口
├── handler/             # 请求处理
│   └── user.go
├── model/               # 数据模型
│   └── user.go
├── middleware/           # 中间件
│   ├── logger.go
│   └── cors.go
└── store/               # 数据存储
    └── memory.go
```

### 2.2 模型定义

```go
type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Age       int       `json:"age,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age,omitempty"`
}

func (r *CreateUserRequest) Validate() error {
    if strings.TrimSpace(r.Name) == "" {
        return errors.New("name is required")
    }
    if !strings.Contains(r.Email, "@") {
        return errors.New("invalid email")
    }
    return nil
}
```

### 2.3 Handler 实现

```go
type UserHandler struct {
    store *UserStore
}

func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // Go 1.22+ 路由方式
    switch r.Method {
    case http.MethodGet:
        if id := r.PathValue("id"); id != "" {
            h.GetByID(w, r)
        } else {
            h.List(w, r)
        }
    case http.MethodPost:
        h.Create(w, r)
    case http.MethodPut:
        h.Update(w, r)
    case http.MethodDelete:
        h.Delete(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    users := h.store.GetAll()
    writeJSON(w, http.StatusOK, Response{
        Code:    200,
        Message: "success",
        Data:    users,
    })
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeJSON(w, http.StatusBadRequest, ErrorResponse{
            Code:    400,
            Message: "invalid request body",
            Error:   err.Error(),
        })
        return
    }

    if err := req.Validate(); err != nil {
        writeJSON(w, http.StatusUnprocessableEntity, ErrorResponse{
            Code:    422,
            Message: "validation failed",
            Error:   err.Error(),
        })
        return
    }

    user := h.store.Create(req)
    writeJSON(w, http.StatusCreated, Response{
        Code:    201,
        Message: "user created",
        Data:    user,
    })
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}
```

---

## 三、查询参数与分页

```go
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    // 解析分页参数
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    if page <= 0 { page = 1 }

    pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
    if pageSize <= 0 { pageSize = 20 }
    if pageSize > 100 { pageSize = 100 }  // 限制最大页面大小

    // 排序
    sortBy := r.URL.Query().Get("sort_by")
    if sortBy == "" { sortBy = "created_at" }
    order := r.URL.Query().Get("order")
    if order == "" { order = "desc" }

    // 搜索
    search := r.URL.Query().Get("q")

    // 查询
    users, total := h.store.List(page, pageSize, sortBy, order, search)

    writeJSON(w, http.StatusOK, ListResponse{
        Code:    200,
        Message: "success",
        Data:    users,
        Meta: &Meta{
            Page:      page,
            PageSize:  pageSize,
            Total:     total,
            TotalPage: (total + pageSize - 1) / pageSize,
        },
    })
}
```

---

## 四、API 版本控制

```go
// 方式1：URL 路径版本（推荐）
mux.HandleFunc("/api/v1/users", v1Handler)
mux.HandleFunc("/api/v2/users", v2Handler)

// 方式2：Header 版本
// Accept: application/vnd.myapi.v2+json

// 方式3：查询参数
// GET /api/users?version=2
```

---

## 五、思考与练习

### 💻 编码练习

```go
// 练习1：完整实现 User CRUD API
// 使用 Go 1.22+ 的增强路由
// 包含参数校验、错误处理、分页

// 练习2：添加搜索和过滤功能
// GET /api/v1/users?q=alice&min_age=18&sort_by=name
```

---

## 六、面试高频考点

**Q1: RESTful API 设计的核心原则？**

**A**: ① 资源用名词复数（`/users` 不是 `/getUser`）② HTTP 方法表达操作（GET/POST/PUT/DELETE）③ 状态码语义化（200/201/400/404/500）④ 无状态（不依赖服务端 session）⑤ 统一响应格式 ⑥ 版本控制（如 `/api/v1`）。

**Q2: PUT 和 PATCH 的区别？**

**A**: PUT 替换整个资源（幂等，缺少的字段会被置空），PATCH 部分更新（只修改传入的字段）。实际开发中 PATCH 更常用，因为客户端通常只知道要改哪几个字段。

**Q3: 分页 API 怎么设计？**

**A**: 常用两种：① Offset 分页 `?page=2&page_size=20`（简单但大偏移性能差）② Cursor 分页 `?cursor=xxx&limit=20`（性能稳定，适合无限滚动）。返回 meta 信息包含 total、当前页、总页数等。

**Q4: 如何处理 API 错误响应？**

**A**: 统一 JSON 格式 `{code, message, details}`。HTTP 状态码 + 业务 code 双重编码。4xx 是客户端错误（参数校验失败返回 400 + 具体字段错误），5xx 是服务端错误（不暴露内部细节，只返回 request_id 供排查）。

**Q5: API 幂等性怎么保证？**

**A**: GET/DELETE/PUT 天然幂等。POST 不幂等，需要额外处理：① 客户端传 Idempotency-Key 头 ② 服务端用 Redis 记录 key→结果，重复请求直接返回缓存结果。

---

## 导航

⬅️ 上一篇 [[01-net-http源码分析]] ｜ ➡️ 下一篇 [[03-中间件模式]] ｜ 🏠 [[Golang README|Go 学习路线图]]
