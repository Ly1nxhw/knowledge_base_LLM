---
tags:
  - MOC
  - golang
  - 知识图谱
  - index
aliases:
  - Go 知识图谱
  - Go 概念地图
---

# Go 知识图谱 — 概念关系地图

> 本文档是 Obsidian 知识图谱的核心节点，展示所有概念之间的关联关系。

---

## 🧠 核心概念关系

```mermaid
graph LR
    subgraph Phase1["Phase 1: 语言基础"]
        A1["[[01-类型系统与变量|类型系统]]"]
        A2["[[02-控制流与函数|控制流与函数]]"]
        A3["[[03-错误处理|错误处理]]"]
        A4["[[04-Slice与Map底层原理|Slice/Map]]"]
        A5["[[05-Struct与方法|Struct]]"]
        A6["[[06-泛型(Generics)|泛型]]"]
        A7["[[07-单元测试与Benchmark|Testing]]"]
        A8["[[08-JSON与序列化|JSON]]"]
    end

    subgraph Phase2C["Phase 2: 并发编程"]
        B1["[[01-Goroutine调度模型(GMP)|Goroutine/GMP]]"]
        B2["[[02-Channel原理与模式|Channel]]"]
        B3["[[03-sync包详解|sync 包]]"]
        B4["[[04-Context机制|Context]]"]
        B5["[[05-并发设计模式|并发模式]]"]
    end

    subgraph Phase2W["Phase 2: 网络与Web"]
        C1["[[01-net-http源码分析|net/http]]"]
        C2["[[02-RESTful-API设计|REST API]]"]
        C3["[[03-中间件模式|中间件]]"]
        C4["[[04-数据库交互(GORM)|GORM]]"]
        C5["[[05-认证与安全|认证/安全]]"]
    end

    A1 --> A4
    A1 --> A5
    A2 --> A3
    A5 --> A6
    A6 --> A4
    A3 --> A7
    A5 --> A8
    A4 --> B3
    A5 --> C1
    A2 --> C3
    A3 --> B4
    B1 --> B2
    B2 --> B3
    B3 --> B4
    B4 --> B5
    B1 --> C1
    B5 --> C3
    C1 --> C2
    C2 --> C3
    C3 --> C4
    C4 --> C5
```

---

## 🔗 跨模块概念映射

### 「类型」贯穿线
```
类型系统 → Slice/Map (复合类型) → sync.Map (并发安全) → GORM (模型定义)
    ↓           ↓                       ↓
  指针       内存布局              sync.Pool (对象复用)
    ↓
  GC/逃逸分析
```

- [[01-类型系统与变量]] → [[04-Slice与Map底层原理]] → [[06-泛型(Generics)|泛型]] → [[03-sync包详解]] → [[04-数据库交互(GORM)]]

### 「函数」贯穿线
```
闭包/高阶函数 → Functional Options → 中间件模式 → HandlerFunc 适配器
       ↓              ↓                  ↓
  装饰器模式      构造函数模式        认证/限流
```

- [[02-控制流与函数]] → [[05-Struct与方法]] → [[03-中间件模式]] → [[01-net-http源码分析]]

### 「错误处理」贯穿线
```
error 接口 → errors.Is/As → Context.Err() → HTTP 状态码 → errgroup
     ↓           ↓              ↓                ↓
 自定义错误    错误链        超时取消        422/500
```

- [[03-错误处理]] → [[04-Context机制]] → [[02-RESTful-API设计]] → [[05-并发设计模式]]

### 「并发」贯穿线
```
Goroutine → Channel → sync → Context → Worker Pool
    ↓          ↓        ↓        ↓           ↓
  GMP调度   Pipeline  Mutex   超时控制    Rate Limiter
    ↓          ↓        ↓        ↓           ↓
  一连接一协程  Fan-out  sync.Map  r.Context()  中间件限流
```

- [[01-Goroutine调度模型(GMP)]] → [[02-Channel原理与模式]] → [[03-sync包详解]] → [[04-Context机制]] → [[05-并发设计模式]]

### 「Web」贯穿线
```
net/http → REST API → 中间件 → 数据库 → 认证
   ↓          ↓          ↓        ↓        ↓
 Handler    路由      Logger   GORM     JWT
 ServeMux   JSON     CORS    事务    bcrypt
```

- [[01-net-http源码分析]] → [[02-RESTful-API设计]] → [[03-中间件模式]] → [[04-数据库交互(GORM)]] → [[05-认证与安全]]

---

## 🏷️ 标签体系

| 标签 | 笔记 |
|------|------|
| #golang | 所有 Go 笔记 |
| #语言基础 | Phase 1 笔记 |
| #并发编程 | 并发相关笔记 |
| #网络Web | Web 开发笔记 |
| #底层原理 | 运行时/编译器 |
| #设计模式 | 模式与最佳实践 |
| #struct #接口 | 面向对象设计 |
| #channel #CSP | 通信共享内存 |
| #context | 请求范围管理 |
| #JWT #安全 | 认证与安全 |

---

## 📚 导航

🏠 [[Golang README|主页]] ｜ 📋 [[implementation_plan|实施计划]]

---

*在 Obsidian 中打开「图谱视图」(Ctrl+G) 可以看到所有笔记的关联关系。*
