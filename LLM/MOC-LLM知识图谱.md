---
tags:
  - MOC
  - LLM
  - 知识图谱
  - index
aliases:
  - LLM 知识图谱
  - AI 概念地图
---

# LLM 知识图谱 — 概念关系地图

> 本文档是 Obsidian 知识图谱的核心节点，展示 AI/LLM 领域所有概念之间的关联关系。

---

## 🧠 核心概念关系

```mermaid
graph LR
    subgraph Phase1["Phase 1: 机器学习基础"]
        A0["[[00-数学基础(线代+概率+信息论)|数学基础]]"]
        A1["[[01-线性回归与梯度下降|线性回归]]"]
        A2["[[02-逻辑回归与分类|逻辑回归]]"]
        A3["[[03-SVM与核方法|SVM]]"]
        A4["[[04-决策树与集成学习|集成学习]]"]
        A5["[[05-模型评估与选择|模型评估]]"]
    end

    subgraph Phase2["Phase 2: 神经网络"]
        B1["[[01-前馈网络与反向传播|MLP/反向传播]]"]
        B2["[[02-激活函数与初始化|激活函数]]"]
        B3["[[03-CNN卷积神经网络|CNN]]"]
        B4["[[04-RNN与LSTM|RNN/LSTM]]"]
        B5["[[05-正则化与优化器|优化器]]"]
    end

    subgraph Phase3["Phase 3: Transformer"]
        C1["[[01-注意力机制详解|注意力机制]]"]
        C2["[[02-Transformer架构全解|Transformer]]"]
        C3["[[03-位置编码|位置编码]]"]
        C4["[[04-BERT与预训练|BERT]]"]
        C5["[[05-GPT系列与自回归生成|GPT]]"]
        C6["[[06-Scaling-Laws|Scaling Laws]]"]
    end

    subgraph Phase4["Phase 4: 工程化实践"]
        D1["[[01-Prompt-Engineering|Prompt]]"]
        D2["[[02-RAG检索增强生成|RAG]]"]
        D3["[[03-Fine-tuning(LoRA-QLoRA)|LoRA]]"]
        D4["[[04-Agent与工具调用|Agent]]"]
        D5["[[05-对齐技术(RLHF-DPO)|RLHF/DPO]]"]
        D6["[[06-推理优化与部署|推理部署]]"]
    end

    A0 --> A1
    A0 --> A2
    A0 --> A3
    A1 --> A2
    A2 --> A3
    A2 --> A4
    A3 --> A5
    A4 --> A5
    A1 --> B1
    A2 --> B1
    A5 --> B5
    B1 --> B2
    B2 --> B3
    B2 --> B4
    B1 --> B5
    B3 --> C1
    B4 --> C1
    C1 --> C2
    C2 --> C3
    C2 --> C4
    C2 --> C5
    C5 --> C6
    C4 --> D1
    C5 --> D1
    C5 --> D3
    C5 --> D5
    D1 --> D2
    D1 --> D4
    D3 --> D6
    D5 --> D6
    C6 --> D6
```

---

## 🔗 跨模块概念映射

### 「损失函数」贯穿线
```
最小二乘法 → 交叉熵 → Hinge Loss → 信息增益 → 反向传播 → 注意力 → PPO Loss
    ↓           ↓          ↓           ↓           ↓          ↓         ↓
 线性回归    逻辑回归     SVM       决策树       MLP     Transformer  RLHF
```

- [[01-线性回归与梯度下降]] → [[02-逻辑回归与分类]] → [[03-SVM与核方法]] → [[01-前馈网络与反向传播]] → [[05-对齐技术(RLHF-DPO)]]

### 「优化」贯穿线
```
梯度下降 → SGD → Momentum → Adam → AdamW → 学习率调度 → 混合精度
    ↓        ↓       ↓         ↓       ↓          ↓           ↓
  收敛性   Mini-batch 动量    自适应  权重衰减   Warmup     FP16/BF16
```

- [[01-线性回归与梯度下降]] → [[05-正则化与优化器]] → [[06-推理优化与部署]]

### 「表示学习」贯穿线
```
特征工程 → 词向量 → CNN 特征图 → RNN 隐状态 → Attention → Embedding → RAG 向量
    ↓         ↓         ↓            ↓            ↓           ↓          ↓
  手工特征  Word2Vec  卷积核     LSTM 记忆    QKV 投影    Token Emb   向量数据库
```

- [[05-模型评估与选择]] → [[03-CNN卷积神经网络]] → [[04-RNN与LSTM]] → [[01-注意力机制详解]] → [[02-RAG检索增强生成]]

### 「序列建模」贯穿线
```
RNN → LSTM → Seq2Seq → Attention → Transformer → GPT → Agent
 ↓      ↓       ↓          ↓           ↓          ↓       ↓
梯度消失 门控   编码解码   对齐函数    自注意力    自回归   工具调用
```

- [[04-RNN与LSTM]] → [[01-注意力机制详解]] → [[02-Transformer架构全解]] → [[05-GPT系列与自回归生成]] → [[04-Agent与工具调用]]

### 「规模化」贯穿线
```
单层感知机 → 深层 MLP → ResNet → Transformer → GPT-3 → GPT-4
   ↓            ↓          ↓         ↓            ↓         ↓
  线性       反向传播    残差连接   注意力     175B参数    MoE
   ↓            ↓          ↓         ↓            ↓         ↓
  不能 XOR    梯度消失    1000层+   并行化     Scaling Law  涌现
```

- [[01-前馈网络与反向传播]] → [[03-CNN卷积神经网络]] → [[02-Transformer架构全解]] → [[06-Scaling-Laws]] → [[06-推理优化与部署]]

---

## 🏷️ 标签体系

| 标签 | 笔记范围 |
|------|---------|
| #LLM | 所有 LLM 笔记 |
| #机器学习 | Phase 1 笔记 |
| #神经网络 | Phase 2 笔记 |
| #Transformer | Phase 3 笔记 |
| #工程化 | Phase 4 笔记 |
| #数学推导 | 含严格数学推导的笔记 |
| #论文精读 | 论文阅读笔记 |
| #PyTorch | 含 PyTorch 代码实现 |
| #损失函数 | 各类损失函数 |
| #优化 #梯度下降 | 优化算法相关 |
| #Attention | 注意力机制 |
| #预训练 #微调 | 预训练与微调技术 |

---

## 📚 导航

🏠 [[LLM README|主页]] ｜ 📋 [[implementation_plan|实施计划]]

---

*在 Obsidian 中打开「图谱视图」(Ctrl+G) 可以看到所有笔记的关联关系。*
