---
tags: [知识库, MOC, 学习路线, index]
aliases:
  - 知识库主页
  - Knowledge Base
  - 学习路线图
---

# 📚 全栈技术知识库

> **目标**：构建从后端到 AI 的完整技术能力栈，涵盖 Go 云原生、大模型工程化、现代前端三大领域。
> 
> 本知识库采用渐进式学习路径：从基础理论 → 工程实践 → 前沿技术，每阶段配有代码实战和面试高频考点。

---

## 🗺️ 知识库总览

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           全栈技术知识库架构                                   │
├──────────────────┬──────────────────┬───────────────────────────────────────┤
│   ☁️ Go 云原生    │   🤖 LLM / AI    │        🎨 前端工程化                   │
│                  │                  │                                       │
│  • 语言基础       │  • 数学/ML基础    │  • 现代前端框架                        │
│  • 并发与网络     │  • 神经网络       │  • TypeScript                         │
│  • 微服务架构     │  • Transformer   │  • Node.js/服务端                     │
│  • 底层原理       │  • 大模型工程     │  • 跨端开发                           │
└──────────────────┴──────────────────┴───────────────────────────────────────┘
```

---

## ☁️ 一、Go 语言与云原生

> **定位**：高并发后端开发、微服务架构、云原生基础设施

### 学习路线

| 阶段 | 周期 | 目标 | 核心内容 |
|------|------|------|---------|
| **Phase 1** | W1-6 | 语言基础 | 类型系统、slice/map、接口、泛型、测试 |
| **Phase 2** | W7-12 | 并发与网络 | Goroutine/GMP、Channel、HTTP、GORM、中间件 |
| **Phase 3** | W13-18 | 微服务云原生 | gRPC、Kafka、Docker、Kubernetes |
| **Phase 4** | W19-24 | 底层原理 | GC、逃逸分析、编译器、性能优化 |

### 核心模块

| 模块 | 笔记数 | 关键词 |
|------|--------|--------|
| [1. 语言基础](Golang/1.语言基础/) | 8 | 类型系统、Slice/Map、Struct、接口、泛型、测试 |
| [2. 并发编程](Golang/2.并发编程/) | 5 | GMP调度、Channel、sync包、Context、并发模式 |
| [3. 网络与Web](Golang/3.网络与Web/) | 5 | net/http、RESTful、中间件、GORM、JWT/安全 |
| [4. 微服务与云原生](Golang/4.微服务与云原生/) | 5 | 架构设计、gRPC/Protobuf、消息队列、Docker、K8s |
| [5. 底层原理](Golang/5.底层原理/) | 5 | GC、接口实现、逃逸分析、编译原理、性能优化 |

### 快速入口

- **新手起步** → [[Golang/1.语言基础/01-类型系统与变量|类型系统]] → [[Golang/2.并发编程/01-Goroutine调度模型(GMP)|GMP调度]]
- **Web开发** → [[Golang/3.网络与Web/01-net-http源码分析|net/http]] → [[Golang/3.网络与Web/04-数据库交互(GORM)|GORM]]
- **微服务** → [[Golang/4.微服务与云原生/01-微服务架构设计|架构设计]] → [[Golang/4.微服务与云原生/02-gRPC与Protobuf|gRPC]]
- **面试准备** → [[Golang/5.底层原理/01-内存管理与GC|GC原理]] → [[Golang/2.并发编程/02-Channel原理与模式|Channel]]

---

## 🤖 二、大模型与 AI 工程

> **定位**：从机器学习基础到 LLM 工程化，完整 AI 能力栈

### 学习路线

| 阶段 | 周期 | 目标 | 核心内容 |
|------|------|------|---------|
| **Phase 1** | W1-6 | 数学与 ML 基础 | 线性代数、概率论、梯度下降、线性/逻辑回归 |
| **Phase 2** | W7-12 | 神经网络 | MLP、CNN、RNN、反向传播、激活函数、优化器 |
| **Phase 3** | W13-18 | Transformer | Tokenizer、Attention、BERT、GPT、位置编码 |
| **Phase 4** | W19-24 | 大模型工程 | 训练/微调、LoRA/RLHF、RAG、Agent、部署优化 |

### 核心模块

| 模块 | 笔记数 | 关键词 |
|------|--------|--------|
| [1. 机器学习基础](LLM/1.机器学习/) | 3 | 数学基础、线性回归、逻辑回归 |
| [2. 神经网络](LLM/2.神经网络/) | 5 | MLP、CNN、RNN/LSTM、激活函数、优化器 |
| [3. Transformer](LLM/3.Transformer/) | 6 | Tokenizer、Attention、BERT、GPT、位置编码、多模态 |
| [4. 大模型工程化](LLM/5.LLM工程化/) | 6 | 训练调参、RAG、LoRA、Agent、RLHF、部署优化 |
| [papers](LLM/papers/) | 4 | Attention、BERT、GPT、LoRA 精读 |
| [code](LLM/code/) | 4 | ML基础、神经网络、Transformer、LLM工程实战 |

### 快速入口

- **新手起步** → [[LLM/1.机器学习/00-数学基础(线代+概率+信息论)|数学基础]] → [[LLM/2.神经网络/01-前馈网络与反向传播|神经网络]]
- **Transformer** → [[LLM/3.Transformer/01-Tokenizer与BPE|Tokenizer]] → [[LLM/3.Transformer/02-Transformer架构全解|Transformer架构]]
- **大模型工程** → [[LLM/5.LLM工程化/01-训练调参与排错指南|训练指南]] → [[LLM/5.LLM工程化/03-Fine-tuning(LoRA-QLoRA)|LoRA微调]]
- **论文精读** → [[LLM/papers/Attention-Is-All-You-Need|Transformer]] → [[LLM/papers/LoRA|LoRA]]

---

## 🎨 三、前端工程化

> **定位**：现代前端技术栈，从基础到工程化实践

### 目录结构

- [1. 现代前端开发](Frontend/1.现代前端开发/)
- [2. TypeScript](Frontend/2.TypeScript/)
- [3. 工程化与性能](Frontend/3.工程化与性能/)
- [4. 框架与生态](Frontend/4.框架与生态/)
- [5. Node.js与服务端](Frontend/5.Node.js与服务端/)
- [6. 测试与质量](Frontend/6.测试与质量/)
- [7. 跨端开发](Frontend/7.跨端开发/)
- [8. AI工程化](Frontend/8.AI工程化/)

---

## 🔖 面试专题索引

### Go 后端高频面试

| 主题 | 入口 | 核心问题 |
|------|------|---------|
| 并发 | [[Golang/2.并发编程/01-Goroutine调度模型(GMP)\|GMP]] | Goroutine vs 线程、调度模型、手写线程池 |
| Channel | [[Golang/2.并发编程/02-Channel原理与模式\|Channel]] | 有缓冲/无缓冲、关闭规则、panic 场景 |
| GC | [[Golang/5.底层原理/01-内存管理与GC\|GC]] | 三色标记、混合写屏障、GC 调优 |
| 接口 | [[Golang/5.底层原理/02-接口底层实现\|接口]] | eface/iface、动态派发、nil 接口陷阱 |
| HTTP | [[Golang/3.网络与Web/01-net-http源码分析\|net/http]] | Handler 接口、并发模型、连接池 |
| 微服务 | [[Golang/4.微服务与云原生/01-微服务架构设计\|架构]] | 服务拆分、CAP、幂等性、分布式事务 |

### LLM 高频面试

| 主题 | 入口 | 核心问题 |
|------|------|---------|
| 线性回归 | [[LLM/1.机器学习/01-线性回归与梯度下降\|梯度下降]] | MLE 推导、梯度下降变体、学习率策略 |
| 逻辑回归 | [[LLM/1.机器学习/02-逻辑回归与分类\|分类]] | BCE 推导、Softmax、多分类、正则化 |
| Transformer | [[LLM/3.Transformer/02-Transformer架构全解\|架构]] | Attention 公式、QKV 计算、位置编码 |
| Tokenizer | [[LLM/3.Transformer/01-Tokenizer与BPE\|BPE]] | 分词算法、词表设计、中文陷阱 |
| LoRA | [[LLM/papers/LoRA\|LoRA]] | 低秩适应原理、超参数选择、显存节省 |
| RLHF | [[LLM/5.LLM工程化/05-对齐技术(RLHF-DPO)\|对齐]] | PPO 三阶段、KL 散度、Reward Hacking |

---

## 🛠️ 工程实战项目

### Go 项目

| 项目 | 位置 | 技术栈 | 目标 |
|------|------|--------|------|
| CLI TODO 管理器 | `Golang/projects/cli-todo/` | 标准库、JSON存储 | 掌握基础语法和文件IO |
| 并发爬虫 | `Golang/projects/concurrent-crawler/` | Goroutine、Channel、Context | 并发模式实战 |
| REST API 服务 | `Golang/3.网络与Web/code/rest_api_server/` | Gin/GORM、JWT、中间件 | Web开发完整流程 |

### LLM 项目

| 项目 | 位置 | 技术栈 | 目标 |
|------|------|--------|------|
| 手写 MLP | [[LLM/code/02-神经网络实战\|神经网络实战]] | NumPy/PyTorch | 理解反向传播和训练流程 |
| Mini GPT | [[LLM/code/03-Transformer实战\|Transformer实战]] | PyTorch | 从零实现 Transformer Decoder |
| RAG 系统 | [[LLM/code/04-LLM工程实战\|LLM工程]] | LangChain/向量库 | 检索增强生成完整 Pipeline |
| LoRA 微调 | [[LLM/code/04-LLM工程实战\|LLM工程]] | transformers/peft | 参数高效微调实践 |

---

## 📊 知识库统计

| 领域 | 笔记数 | 代码实战 | 面试问答 | 阶段 |
|------|--------|---------|---------|------|
| Go | 28 | 3 个项目 | 25+ 高频题 | 4 阶段 |
| LLM | 29 | 4 篇代码 | 30+ 高频题 | 4 阶段 |
| Frontend | 55 | - | - | 8 模块 |

---

## 🎯 学习建议

### 后端工程师 → AI 工程

```
已有：Go 并发、微服务、系统设计
补充：
  1. [[LLM/1.机器学习/00-数学基础(线代+概率+信息论)|数学基础]] (2周)
  2. [[LLM/2.神经网络/01-前馈网络与反向传播|神经网络]] (2周)
  3. [[LLM/3.Transformer/02-Transformer架构全解|Transformer]] (2周)
  4. [[LLM/5.LLM工程化/01-训练调参与排错指南|LLM工程化]] (4周)
目标：具备 LLM 微调、部署、应用开发能力
```

### AI 工程师 → 后端工程

```
已有：ML/DL 理论、PyTorch
补充：
  1. [[Golang/1.语言基础/01-类型系统与变量|Go基础]] (2周)
  2. [[Golang/2.并发编程/01-Goroutine调度模型(GMP)|并发编程]] (2周)
  3. [[Golang/3.网络与Web/02-RESTful-API设计|Web开发]] (2周)
  4. [[Golang/4.微服务与云原生/01-微服务架构设计|微服务]] (4周)
目标：具备高并发服务设计、部署、运维能力
```

---

## 📚 推荐资源

### Go 领域

| 类型 | 资源 | 说明 |
|------|------|------|
| 书籍 | 《The Go Programming Language》| 语言圣经 |
| 书籍 | 《Go 语言设计与实现》(draveness) | 底层原理 |
| 在线 | [Go by Example](https://gobyexample.com) | 语法速查 |
| 在线 | [Go 语言原本](https://golang.design/under-the-hood/) | 运行时源码 |

### AI 领域

| 类型 | 资源 | 说明 |
|------|------|------|
| 课程 | 吴恩达 Machine Learning Specialization | ML 基础 |
| 课程 | Stanford CS224n (NLP) | 自然语言处理 |
| 书籍 | 《动手学深度学习》(d2l.ai) | 理论+实践 |
| 项目 | [nanoGPT](https://github.com/karpathy/nanoGPT) | 极简 GPT |
| 视频 | Andrej Karpathy "Let's build GPT" | 从零手写 |

### 前端领域

| 类型 | 资源 | 说明 |
|------|------|------|
| 文档 | [MDN Web Docs](https://developer.mozilla.org) | Web 标准 |
| 书籍 | 《JavaScript 高级程序设计》| JS 深度 |
| 在线 | [TypeScript Handbook](https://www.typescriptlang.org/docs/) | TS 官方 |

---

## 📁 知识库结构

```
knowledge_base_LLM/
├── 📄 README.md              # 本文件 - 总览入口
├── ☁️ Golang/               # Go 语言与云原生
│   ├── README.md             # Go 学习路线图
│   ├── 1.语言基础/          # 8 篇笔记
│   ├── 2.并发编程/          # 5 篇笔记
│   ├── 3.网络与Web/         # 5 篇笔记
│   ├── 4.微服务与云原生/     # 5 篇笔记
│   └── 5.底层原理/          # 5 篇笔记
├── 🤖 LLM/                  # 大模型与 AI
│   ├── README.md             # LLM 学习路线图
│   ├── 1.机器学习/          # 3 篇笔记（精简核心）
│   ├── 2.神经网络/          # 5 篇笔记
│   ├── 3.Transformer/       # 6 篇笔记
│   ├── 5.LLM工程化/         # 6 篇笔记
│   ├── papers/              # 4 篇论文精读
│   └── code/                # 4 篇代码实战
├── 🎨 Frontend/             # 前端工程化
│   └── ...
└── .obsidian/               # Obsidian 配置
```

---

## 📝 使用指南

### 阅读方式

1. **Obsidian** (推荐)：安装 Obsidian，打开本文件夹作为 Vault，享受双向链接、图谱视图
2. **VS Code**：安装 Markdown 插件，直接阅读源码
3. **GitHub**：在线浏览，注意 WikiLink 格式链接在 GitHub 上无法直接跳转

### 标签系统

- `#面试题` - 面试高频考点
- `#代码实战` - 动手实践内容
- `#TODO` - 待完善内容

### 贡献与反馈

本知识库为个人学习整理，持续更新中。如有问题或建议，欢迎通过以下方式联系：
- GitHub Issues
- Pull Request

---

## 🚧 更新日志

| 日期 | 内容 |
|------|------|
| 2024-04 | Go 微服务 5 篇 + SDK 代码补充 |
| 2024-04 | Go Web 5 篇 + 面试题补充 |
| 2024-04 | LLM ML 精简重构（删除 SVM/决策树，聚焦核心） |
| 2024-04 | LLM NN 扩充（计算图、现代激活函数、面试 Q&A） |
| 2024-04 | 论文精读扩充（4 篇 + 面试考点） |
| 2024-04 | 新增 Tokenizer/BPE 专篇 |
| 2024-04 | 新增训练调参与排错指南 |
| 2024-04 | 统一更新 README 导航 |

---

**开始你的学习之旅** 👉 [[Golang/README|Go 路线图]] | [[LLM/README|LLM 路线图]]
