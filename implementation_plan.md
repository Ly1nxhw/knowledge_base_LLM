# 全栈 AI 工程师学习规划

> **目标定位**：成为能够独立设计、开发、部署 **AI 驱动的全栈应用** 的工程师。
> 三条学习路线最终汇聚为一个完整的工程能力闭环。

## 设计理念

```
┌─────────────────────────────────────────────────────┐
│                  全栈 AI 应用                        │
│  ┌───────────┐  ┌───────────┐  ┌──────────────────┐ │
│  │  Frontend  │◄─►│  Backend  │◄─►│   AI / LLM     │ │
│  │  Vue + TS  │  │  Golang   │  │  Transformer    │ │
│  └───────────┘  └───────────┘  └──────────────────┘ │
│       UI/UX         API/Infra       Intelligence    │
└─────────────────────────────────────────────────────┘
```

三条路线不是孤立的，而是一个系统的三个维度：
- **前端**：用户交互层，负责展示与体验
- **Go 后端**：服务基础设施层，负责性能与可靠性
- **LLM / AI**：智能层，负责理解、生成与决策

## 总体阶段规划

| 阶段 | 时间 | 主题 | 目标 |
|------|------|------|------|
| **Phase 1** | 第 1-6 周 | 基础筑基 | 三条线各自打好语言/工具/原理基础 |
| **Phase 2** | 第 7-12 周 | 深入核心 | 掌握各领域核心框架与设计模式 |
| **Phase 3** | 第 13-18 周 | 工程实战 | 各领域独立项目实战，积累工程经验 |
| **Phase 4** | 第 19-24 周 | 融合贯通 | Capstone 全栈 AI 项目，三线合一 |

---

## Phase 1：基础筑基（第 1-6 周）

### Golang 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 语言基础 | 类型系统、控制流、函数、错误处理 | 笔记 + 练习代码 |
| 数据结构 | slice/map/struct 底层实现原理 | 源码分析笔记 |
| 并发模型 | goroutine、channel、CSP 模型原理 | 原理图解笔记 |
| 内存管理 | GC 机制（三色标记法）、逃逸分析 | 原理笔记 |

#### 工程实践
- 搭建 Go 开发环境，掌握 `go mod` 依赖管理
- 完成 50+ 道 LeetCode（Go 实现），熟悉语言手感
- 实现一个简单的 CLI 工具（如 TODO 管理器）

---

### 前端路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| JavaScript 核心 | 原型链、闭包、事件循环、异步模型 | 原理笔记 |
| TypeScript | 类型系统、泛型、类型体操 | 笔记 + 类型挑战 |
| 浏览器原理 | 渲染流水线、重排重绘、V8 引擎 | 原理图解 |
| CSS 进阶 | Flexbox/Grid 布局、动画、响应式 | 实践 Demo |

#### 工程实践
- TypeScript 类型体操（type-challenges）
- 手写 Promise、EventEmitter、深拷贝等核心 API
- 用纯 HTML/CSS/JS 实现 3 个精美页面

---

### LLM 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 数学基础 | 线性代数、概率论、信息论核心概念 | 公式推导笔记 |
| 机器学习 | 线性回归、逻辑回归、SVM、决策树、集成学习 | 算法实现 + 笔记 |
| 优化理论 | 梯度下降、Adam、学习率调度 | 可视化实验 |
| 评估方法 | 交叉验证、偏差-方差权衡、正则化 | 实验报告 |

#### 工程实践
- 用 NumPy 手写线性回归、逻辑回归
- 用 Scikit-learn 完成 3 个经典数据集的完整 ML Pipeline
- 搭建 Jupyter 实验环境，养成实验记录习惯

---

## Phase 2：深入核心（第 7-12 周）

### Golang 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 接口与多态 | interface 底层实现、类型断言 | 源码分析 |
| 并发模式 | sync 包、Context、errgroup、Worker Pool | 模式笔记 |
| 网络编程 | net/http 源码、TCP/HTTP 协议 | 协议分析 |
| 数据库交互 | database/sql、ORM（GORM）、连接池 | 实践笔记 |

#### 工程实践
- 不用框架，用 `net/http` 手写一个 RESTful API 服务
- 实现一个并发爬虫（goroutine + channel + rate limiting）
- 学习 Gin/Echo 框架，理解中间件模式

---

### 前端路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| Vue 3 核心 | 响应式原理（Proxy）、虚拟 DOM、Diff 算法 | 源码阅读笔记 |
| 状态管理 | Pinia 原理、单向数据流 | 原理笔记 |
| 组件设计 | 组合式 API、设计模式、组件通信 | 最佳实践文档 |
| 工程化 | Vite 原理、ESBuild、模块化（ESM） | 配置实践 |

#### 工程实践
- 手写一个迷你 Vue 响应式系统（reactive + effect + ref）
- 用 Vue 3 + TS + Pinia 开发一个完整的 Dashboard 应用
- 学习组件库设计，封装 5+ 个高质量通用组件

---

### LLM 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 神经网络 | 前馈网络、反向传播推导、激活函数 | 手写 BP 推导 |
| CNN | 卷积原理、经典架构（ResNet）、特征可视化 | 论文笔记 |
| RNN/LSTM | 序列建模、梯度消失/爆炸、门控机制 | 原理笔记 |
| 注意力机制 | Self-Attention、Multi-Head Attention 数学推导 | 公式推导笔记 |

#### 工程实践
- 用 PyTorch 从零实现一个 MLP，在 MNIST 上训练
- 实现 CNN 图像分类器（CIFAR-10）
- 用 PyTorch 手写 Self-Attention 模块
- 学习 PyTorch 训练流程最佳实践（DataLoader, 混合精度, TensorBoard）

---

## Phase 3：工程实战（第 13-18 周）

### Golang 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 微服务架构 | 服务发现、负载均衡、熔断降级 | 架构设计文档 |
| gRPC & Protobuf | 序列化原理、RPC 通信模型 | 协议分析笔记 |
| 消息队列 | Kafka/RabbitMQ 原理、生产者消费者模式 | 原理笔记 |
| 容器化 | Docker 原理（Namespace/Cgroups）、K8s 基础 | 部署实践 |

#### 工程实践
- **项目：API Gateway**
  - 实现反向代理、路由匹配、中间件链
  - 集成 JWT 认证、Rate Limiting、日志链路追踪
  - Docker 容器化部署
- 编写完整的单元测试和基准测试

---

### 前端路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| 性能优化 | 虚拟列表、懒加载、Tree Shaking、Code Splitting | 优化案例 |
| 测试 | Vitest 单元测试、Cypress E2E 测试 | 测试实践 |
| SSR/SSG | Nuxt 3 原理、同构渲染 | 原理笔记 |
| 微前端 | 模块联邦、qiankun 原理 | 架构分析 |

#### 工程实践
- **项目：AI Chat Web App**
  - Vue 3 + TS + Pinia
  - Markdown 渲染、代码高亮、流式输出
  - 对话管理、Prompt 模板、多模型切换
  - 响应式设计 + PWA

---

### LLM 路线

#### 理论学习
| 主题 | 内容 | 产出 |
|------|------|------|
| Transformer 架构 | 完整架构解析、位置编码、LayerNorm | 逐层分析笔记 |
| GPT 系列 | 自回归生成、因果注意力、Scaling Laws | 论文精读 |
| BERT 系列 | 双向编码、MLM/NSP 预训练任务 | 论文精读 |
| 训练技术 | 分布式训练、混合精度、梯度累积、DeepSpeed | 实践笔记 |

#### 工程实践
- **项目：从零实现 GPT**
  - 用 PyTorch 实现完整的 Transformer Decoder
  - 在小数据集上训练一个字符级/词级语言模型
  - 实现 Top-k、Top-p 采样策略
  - 可视化 Attention 权重

---

## Phase 4：融合贯通（第 19-24 周）

### LLM 进阶理论
| 主题 | 内容 | 产出 |
|------|------|------|
| Prompt Engineering | 思维链（CoT）、Few-shot、角色提示 | 技巧文档 |
| RAG | 检索增强生成原理、向量数据库 | 架构设计 |
| Fine-tuning | LoRA/QLoRA、PEFT 原理 | 微调实验 |
| Agent 框架 | ReAct、Function Calling、工具使用 | 原理笔记 |
| 对齐技术 | RLHF、DPO、Constitutional AI | 论文笔记 |

### Capstone 项目：全栈 AI 应用平台

> 一个将三条路线融会贯通的综合项目

```
┌──────────────── 系统架构 ─────────────────┐
│                                           │
│  ┌─────────────────────────────────────┐  │
│  │     Frontend (Vue 3 + TypeScript)   │  │
│  │  - Chat UI（流式渲染）               │  │
│  │  - 知识库管理界面                    │  │
│  │  - Prompt 工程可视化                 │  │
│  │  - 数据可视化 Dashboard              │  │
│  └──────────────┬──────────────────────┘  │
│                 │ HTTP/WebSocket           │
│  ┌──────────────▼──────────────────────┐  │
│  │       Backend (Go + Gin)            │  │
│  │  - RESTful API + WebSocket 服务      │  │
│  │  - 用户认证 & 权限管理               │  │
│  │  - 会话管理 & 消息持久化             │  │
│  │  - LLM API 代理 & 流式转发          │  │
│  │  - 向量数据库集成 (Milvus/Qdrant)   │  │
│  └──────────────┬──────────────────────┘  │
│                 │ gRPC / HTTP              │
│  ┌──────────────▼──────────────────────┐  │
│  │       AI Service (Python)           │  │
│  │  - RAG Pipeline                     │  │
│  │  - Embedding 服务                    │  │
│  │  - 模型推理 / 微调服务               │  │
│  │  - Agent 编排引擎                    │  │
│  └─────────────────────────────────────┘  │
│                                           │
│  基础设施：Docker + PostgreSQL + Redis    │
└───────────────────────────────────────────┘
```

#### 项目里程碑
| 周次 | 里程碑 | 交付物 |
|------|--------|--------|
| W19-20 | 后端骨架 | Go API 服务 + 数据库设计 + 用户系统 |
| W21-22 | AI 服务 | RAG Pipeline + Embedding + 模型接入 |
| W23 | 前端开发 | Chat UI + 知识库管理 + Dashboard |
| W24 | 集成部署 | Docker Compose 一键部署 + 文档 |

---

## 目录结构规划

```
f:\knowledge_base\
├── README.md                          # 总览导航
│
├── Golang\
│   ├── README.md                      # Go 学习路线图
│   ├── 1.语言基础\
│   │   ├── 01-类型系统与变量.md
│   │   ├── 02-控制流与函数.md
│   │   ├── 03-错误处理.md
│   │   ├── 04-Slice与Map底层原理.md
│   │   ├── 05-Struct与方法.md
│   │   └── code\                      # 练习代码
│   ├── 2.并发编程\
│   │   ├── 01-Goroutine调度模型(GMP).md
│   │   ├── 02-Channel原理与模式.md
│   │   ├── 03-sync包详解.md
│   │   ├── 04-Context机制.md
│   │   ├── 05-并发设计模式.md
│   │   └── code\
│   ├── 3.网络与Web\
│   │   ├── 01-net-http源码分析.md
│   │   ├── 02-RESTful-API设计.md
│   │   ├── 03-中间件模式.md
│   │   ├── 04-数据库交互(GORM).md
│   │   ├── 05-认证与安全.md
│   │   └── code\
│   ├── 4.微服务与云原生\
│   │   ├── 01-微服务架构设计.md
│   │   ├── 02-gRPC与Protobuf.md
│   │   ├── 03-消息队列.md
│   │   ├── 04-Docker与容器化.md
│   │   ├── 05-Kubernetes基础.md
│   │   └── code\
│   ├── 5.底层原理\
│   │   ├── 01-内存管理与GC.md
│   │   ├── 02-接口底层实现.md
│   │   ├── 03-逃逸分析.md
│   │   ├── 04-编译原理概述.md
│   │   └── 05-性能优化与Profiling.md
│   └── projects\
│       ├── cli-todo\                  # CLI 工具项目
│       ├── concurrent-crawler\        # 并发爬虫
│       └── api-gateway\              # API 网关
│
├── Js&Ts&&VUE\
│   ├── README.md                      # 前端学习路线图
│   ├── 1.JavaScript核心\
│   │   ├── 01-执行上下文与作用域.md
│   │   ├── 02-原型链与继承.md
│   │   ├── 03-闭包与高阶函数.md
│   │   ├── 04-事件循环与异步.md
│   │   ├── 05-Promise与异步编程.md
│   │   └── code\
│   ├── 2.TypeScript\
│   │   ├── 01-类型系统基础.md
│   │   ├── 02-泛型编程.md
│   │   ├── 03-高级类型与类型体操.md
│   │   ├── 04-声明文件与模块.md
│   │   └── code\
│   ├── 3.Vue3深入\
│   │   ├── 01-响应式原理(Proxy).md
│   │   ├── 02-虚拟DOM与Diff算法.md
│   │   ├── 03-组合式API设计.md
│   │   ├── 04-Pinia状态管理.md
│   │   ├── 05-Vue-Router原理.md
│   │   └── code\
│   ├── 4.工程化\
│   │   ├── 01-Vite原理与配置.md
│   │   ├── 02-模块化(ESM).md
│   │   ├── 03-性能优化.md
│   │   ├── 04-测试(Vitest+Cypress).md
│   │   ├── 05-SSR与Nuxt3.md
│   │   └── code\
│   ├── 5.浏览器原理\
│   │   ├── 01-渲染流水线.md
│   │   ├── 02-V8引擎.md
│   │   ├── 03-网络与安全.md
│   │   └── 04-存储与缓存.md
│   └── projects\
│       ├── mini-vue\                  # 手写迷你 Vue
│       ├── dashboard-app\             # Dashboard 应用
│       └── ai-chat-web\              # AI 聊天应用
│
├── LLM\
│   ├── README.md                      # LLM 学习路线图
│   ├── 1.机器学习\
│   │   ├── 00-数学基础(线代+概率+信息论).md
│   │   ├── 01-线性回归与梯度下降.md
│   │   ├── 02-逻辑回归与分类.md
│   │   ├── 03-SVM与核方法.md
│   │   ├── 04-决策树与集成学习.md
│   │   ├── 05-模型评估与选择.md
│   │   └── code\
│   ├── 2.神经网络\
│   │   ├── 01-前馈网络与反向传播.md
│   │   ├── 02-激活函数与初始化.md
│   │   ├── 03-CNN卷积神经网络.md
│   │   ├── 04-RNN与LSTM.md
│   │   ├── 05-正则化与优化器.md
│   │   └── code\
│   ├── 3.Transformer\
│   │   ├── 01-注意力机制详解.md
│   │   ├── 02-Transformer架构全解.md
│   │   ├── 03-位置编码.md
│   │   ├── 04-BERT与预训练.md
│   │   ├── 05-GPT系列与自回归生成.md
│   │   ├── 06-Scaling-Laws.md
│   │   └── code\
│   ├── 4.大模型工程化实践\
│   │   ├── 01-Prompt-Engineering.md
│   │   ├── 02-RAG检索增强生成.md
│   │   ├── 03-Fine-tuning(LoRA-QLoRA).md
│   │   ├── 04-Agent与工具调用.md
│   │   ├── 05-对齐技术(RLHF-DPO).md
│   │   ├── 06-推理优化与部署.md
│   │   └── code\
│   └── papers\                        # 论文精读笔记
│       ├── Attention-Is-All-You-Need.md
│       ├── BERT.md
│       ├── GPT-series.md
│       └── LoRA.md
│
└── Capstone\                          # 毕业设计级项目
    ├── README.md                      # 项目说明
    ├── architecture.md                # 架构设计文档
    ├── backend\                       # Go 后端
    ├── frontend\                      # Vue 前端
    └── ai-service\                    # Python AI 服务
```

---

## 推荐学习资源

### Golang
| 类型 | 资源 | 说明 |
|------|------|------|
| 书籍 | 《The Go Programming Language》 | 语言圣经 |
| 书籍 | 《Go 语言设计与实现》(draveness) | 底层原理 |
| 在线 | [Go by Example](https://gobyexample.com) | 语法速查 |
| 在线 | [Go 语言原本](https://golang.design/under-the-hood/) | 运行时源码 |
| 视频 | 极客时间《Go 语言核心 36 讲》 | 系统学习 |

### 前端
| 类型 | 资源 | 说明 |
|------|------|------|
| 书籍 | 《JavaScript 高级程序设计》(红宝书) | JS 基础 |
| 书籍 | 《你不知道的 JavaScript》 | 深入原理 |
| 在线 | [TypeScript 类型体操](https://github.com/type-challenges/type-challenges) | TS 进阶 |
| 在线 | [Vue 3 官方文档](https://vuejs.org) | 框架学习 |
| 源码 | [mini-vue](https://github.com/cuixueshe/mini-vue) | 源码学习 |

### LLM
| 类型 | 资源 | 说明 |
|------|------|------|
| 课程 | 吴恩达 Machine Learning Specialization | ML 基础 |
| 课程 | Stanford CS231n / CS224n | CV/NLP 进阶 |
| 书籍 | 《动手学深度学习》(d2l) | 理论+实践 |
| 论文 | Attention Is All You Need | Transformer 原文 |
| 项目 | [nanoGPT](https://github.com/karpathy/nanoGPT) | 从零实现 GPT |
| 课程 | Andrej Karpathy "Let's build GPT" | 视频讲解 |

---

## 里程碑检查点

### ✅ Phase 1 完成标志
- [ ] 能用 Go 写出符合惯例的、有错误处理的 CLI 程序
- [ ] 能用 TS 手写 Promise，理解事件循环执行结果
- [ ] 能用 NumPy 从零实现线性/逻辑回归并解释数学原理

### ✅ Phase 2 完成标志
- [ ] 能用 Go 手写一个支持中间件的 HTTP 服务器
- [ ] 能手写一个迷你 Vue 响应式系统
- [ ] 能用 PyTorch 手写 Self-Attention 并训练一个 MNIST 分类器

### ✅ Phase 3 完成标志
- [ ] 完成 Go API Gateway 项目，包含测试和 Docker 部署
- [ ] 完成 Vue AI Chat 应用，支持流式输出和 Markdown 渲染
- [ ] 从零实现一个可训练的 GPT 模型

### ✅ Phase 4 完成标志
- [ ] 完成全栈 AI 应用的设计、开发和部署
- [ ] 能清晰讲解从用户输入到 AI 响应的完整数据流
- [ ] 撰写完整的技术博客/文档，形成个人知识体系

---

## User Review Required

> [!IMPORTANT]
> 以下问题需要你的反馈来调整规划：

1. **时间安排**：每周预计可投入多少小时学习？当前规划以每周 15-20 小时为基准，需要调整吗？
2. **优先级**：三条线是否有优先级差异？比如工作中更急需哪个方向？
3. **基础水平**：
   - Go：是零基础还是有其他语言经验？
   - 前端：JS/TS 基础如何？是否用过 Vue？
   - LLM：从你的对话历史看有 PyTorch 经验，ML 理论基础如何？
4. **Capstone 项目**：全栈 AI 应用这个方向是否符合你的兴趣？有没有更想做的具体产品？
5. **笔记模板**：每篇笔记是否需要我生成统一的模板（包含概念、原理、代码、思考题等板块）？

## Open Questions

> [!WARNING]
> 目录 `Js&Ts&&VUE` 的命名包含 `&&` 和 `&` 特殊字符，在某些工具中可能造成路径问题。建议重命名为 `Frontend` 或 `JS-TS-Vue`，是否同意？
