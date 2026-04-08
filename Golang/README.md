---
tags:
  - golang
  - MOC
  - 学习路线
  - index
aliases:
  - Go 学习路线图
  - Golang 导航
  - Golang README
---

# Go 语言学习路线图

> **目标**：从语言基础到云原生微服务，构建扎实的后端工程能力。

## 学习路线总览

```
Phase 1 (W1-6)        Phase 2 (W7-12)       Phase 3 (W13-18)      Phase 4 (W19-24)
┌──────────────┐      ┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│   语言基础    │ ──▶  │  并发与网络   │ ──▶  │  微服务实战   │ ──▶  │  全栈融合     │
│  类型/函数    │      │  goroutine   │      │  API Gateway │      │  Capstone    │
│  slice/map   │      │  net/http    │      │  gRPC/MQ     │      │  项目         │
│  struct/err  │      │  Gin/GORM    │      │  Docker/K8s  │      │              │
└──────────────┘      └──────────────┘      └──────────────┘      └──────────────┘
```

---

## 📘 Phase 1 — 语言基础

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-类型系统与变量]] | 类型分类、零值、string、byte/rune、指针、new/make |
| 02 | [[02-控制流与函数]] | if/switch/for、闭包、defer、init、Functional Options |
| 03 | [[03-错误处理]] | error 接口、哨兵错误、`%w` 包装、panic/recover |
| 04 | [[04-Slice与Map底层原理]] | 内存布局、扩容策略、共享陷阱、sync.Map |
| 05 | [[05-Struct与方法]] | 值/指针接收者、嵌入组合、构造函数、Builder |
| 06 | [[06-泛型(Generics)]] | 类型参数、约束、slices/maps 包、泛型实战模式 |
| 07 | [[07-单元测试与Benchmark]] | 表驱动测试、httptest、Benchmark、覆盖率、race |
| 08 | [[08-JSON与序列化]] | struct tag、omitempty、RawMessage、自定义编解码 |

**🛠️ 项目**: CLI TODO 管理器 → `projects/cli-todo/`

---

## 🔄 Phase 2 — 并发编程

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-Goroutine调度模型(GMP)]] | G/M/P、Work Stealing、Hand-off、异步抢占 |
| 02 | [[02-Channel原理与模式]] | hchan 底层、Pipeline、Fan-out/Fan-in、select |
| 03 | [[03-sync包详解]] | Mutex、RWMutex、WaitGroup、Once、Pool、atomic |
| 04 | [[04-Context机制]] | 取消传播、WithTimeout、WithValue、最佳实践 |
| 05 | [[05-并发设计模式]] | Worker Pool、errgroup、Rate Limiter、熔断器 |

---

## 🌐 Phase 2 — 网络与 Web

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-net-http源码分析]] | Handler 接口、ServeMux、请求处理流程、Transport |
| 02 | [[02-RESTful-API设计]] | REST 原则、状态码、统一响应格式、分页 |
| 03 | [[03-中间件模式]] | 洋葱模型、Logger/CORS/Auth/Recovery |
| 04 | [[04-数据库交互(GORM)]] | database/sql、GORM CRUD、关联、事务 |
| 05 | [[05-认证与安全]] | JWT、bcrypt、SQL 注入防护、RBAC |

**🛠️ 项目**: 并发爬虫 → `projects/concurrent-crawler/` ｜ RESTful API → `3.网络与Web/code/rest_api_server/`

---

## ☁️ Phase 3 — 微服务与云原生

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-微服务架构设计]] | 拆分策略、API Gateway、Clean Architecture、可观测性 |
| 02 | [[02-gRPC与Protobuf]] | Protobuf、四种通信模式、Interceptor |
| 03 | [[03-消息队列]] | Kafka/RabbitMQ、生产者/消费者、幂等性 |
| 04 | [[04-Docker与容器化]] | 多阶段构建、镜像优化、Docker Compose |
| 05 | [[05-Kubernetes基础]] | Pod/Deployment/Service/Ingress、K8s 实践 |

---

## ⚙️ 底层原理 *(贯穿)*

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-内存管理与GC]] | TCMalloc、三色标记、GC 调优、连续栈 |
| 02 | [[02-接口底层实现]] | eface/iface、itab、动态派发、nil 陷阱 |
| 03 | [[03-逃逸分析]] | 逃逸场景、`-gcflags="-m"`、优化策略 |
| 04 | [[04-编译原理概述]] | 词法/语法/SSA、内联、BCE、交叉编译 |
| 05 | [[05-性能优化与Profiling]] | benchmark、pprof、trace、优化方法论 |

---

## 🔖 概念索引（按标签）

### 基础设施
- #类型系统 — [[01-类型系统与变量]]
- #slice #map — [[04-Slice与Map底层原理]]
- #struct #接口 — [[05-Struct与方法]]
- #错误处理 — [[03-错误处理]]

### 并发
- #goroutine #GMP — [[01-Goroutine调度模型(GMP)]]
- #channel #CSP — [[02-Channel原理与模式]]
- #sync #mutex #atomic — [[03-sync包详解]]
- #context — [[04-Context机制]]

### Web 开发
- #net-http #Handler — [[01-net-http源码分析]]
- #REST #API — [[02-RESTful-API设计]]
- #中间件 — [[03-中间件模式]]
- #GORM #数据库 — [[04-数据库交互(GORM)]]
- #JWT #安全 — [[05-认证与安全]]

### 微服务
- #微服务 — [[01-微服务架构设计]]
- #gRPC #protobuf — [[02-gRPC与Protobuf]]
- #消息队列 #Kafka — [[03-消息队列]]
- #Docker — [[04-Docker与容器化]]
- #Kubernetes — [[05-Kubernetes基础]]

### 底层
- #GC #内存管理 — [[01-内存管理与GC]]
- #接口 — [[02-接口底层实现]]
- #逃逸分析 — [[03-逃逸分析]]
- #编译器 — [[04-编译原理概述]]
- #pprof #性能优化 — [[05-性能优化与Profiling]]

---

## 推荐资源

| 类型 | 资源 | 说明 |
|------|------|------|
| 📖 书籍 | 《The Go Programming Language》 | 语言圣经 |
| 📖 书籍 | 《Go 语言设计与实现》(draveness) | 底层原理 |
| 🌐 在线 | [Go by Example](https://gobyexample.com) | 语法速查 |
| 🌐 在线 | [Go 语言原本](https://golang.design/under-the-hood/) | 运行时源码 |
| 🎥 视频 | 极客时间《Go 语言核心 36 讲》 | 系统学习 |

## 当前进度

- [x] Phase 1：语言基础 ✅
- [x] Phase 2：并发与网络 ✅
- [x] Phase 3：微服务与云原生 ✅
- [x] Phase 4：底层原理 ✅
