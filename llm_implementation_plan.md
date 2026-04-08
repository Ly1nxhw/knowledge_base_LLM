# LLM 知识库建设 — 实施计划

## 现状分析

| 组件 | 状态 | 说明 |
|------|------|------|
| `LLM/1.机器学习/` | ✅ 完成 | 6 篇笔记（数学基础 + 5 个算法） |
| `LLM/2.神经网络/` | ✅ 完成 | 5 篇笔记（MLP/CNN/RNN/LSTM/优化器） |
| `LLM/3.Transformer/` | ✅ 完成 | 6 篇笔记（Attention → Scaling Laws） |
| `LLM/4.大模型工程化实践/` | ✅ 完成 | 6 篇笔记（Prompt → 推理部署） |
| `LLM/README.md` | ✅ 完成 | 路线图导航 |
| `LLM/MOC-LLM知识图谱.md` | ✅ 完成 | 概念关系地图（含 Mermaid 图） |
| `LLM/papers/` | ✅ 完成 | 4 篇论文精读 |
| `LLM/未命名.md` | ✅ 已删除 | - |

> [!SUCCESS]
> Golang 路线已 100% 完成，Frontend 路线已部分完成，**LLM 路线已 100% 完成**（全部 5 批次 27 篇笔记）。

---

## 笔记模板规范

所有 LLM 笔记将遵循与 Golang 笔记一致的结构（参照 `01-Goroutine调度模型(GMP).md`）：

```markdown
---
tags: [LLM, 模块标签, 具体概念标签]
aliases: [别名列表]
phase: N
---

# 标题

> **学习目标**：简要描述本篇目标

> [!info] 🔗 关联知识
> - 前置知识 → [[链接]]
> - 后续知识 → [[链接]]

---

## 一、概念引入（Why）
## 二、核心原理（What）
## 三、数学推导 / 算法细节（How）
## 四、代码实现
## 五、实验与可视化
## 六、常见问题与陷阱
## 七、思考与练习
## 八、关键要点总结

---

## 导航
⬅️ 上一篇 | ➡️ 下一篇 | 🏠 主页
```

---

## 分批执行策略

由于内容量较大（20+ 篇深度笔记），建议分 **5 批** 执行：

### 批次 1：基础设施 + 机器学习（本次执行）

> [!IMPORTANT]
> 先完成导航框架和第一个模块，建立可用的骨架。

| # | 文件 | 类型 |
|---|------|------|
| 1 | `LLM/README.md` | [NEW] 路线图导航 |
| 2 | `LLM/MOC-LLM知识图谱.md` | [NEW] 概念关系地图 |
| 3 | `LLM/1.机器学习/00-数学基础(线代+概率+信息论).md` | [NEW] 机器学习数学前置 |
| 4 | `LLM/1.机器学习/01-线性回归与梯度下降.md` | [NEW] ML 入门 |
| 5 | `LLM/1.机器学习/02-逻辑回归与分类.md` | [NEW] 分类基础 |
| 6 | `LLM/1.机器学习/03-SVM与核方法.md` | [NEW] 支持向量机 |
| 7 | `LLM/1.机器学习/04-决策树与集成学习.md` | [NEW] 决策树与 Boosting |
| 8 | `LLM/1.机器学习/05-模型评估与选择.md` | [NEW] 评估方法 |

### 批次 2：神经网络

| # | 文件 | 类型 |
|---|------|------|
| 1 | `LLM/2.神经网络/01-前馈网络与反向传播.md` | [NEW] |
| 2 | `LLM/2.神经网络/02-激活函数与初始化.md` | [NEW] |
| 3 | `LLM/2.神经网络/03-CNN卷积神经网络.md` | [NEW] |
| 4 | `LLM/2.神经网络/04-RNN与LSTM.md` | [NEW] |
| 5 | `LLM/2.神经网络/05-正则化与优化器.md` | [NEW] |

### 批次 3：Transformer

| # | 文件 | 类型 |
|---|------|------|
| 1 | `LLM/3.Transformer/01-注意力机制详解.md` | [NEW] |
| 2 | `LLM/3.Transformer/02-Transformer架构全解.md` | [NEW] |
| 3 | `LLM/3.Transformer/03-位置编码.md` | [NEW] |
| 4 | `LLM/3.Transformer/04-BERT与预训练.md` | [NEW] |
| 5 | `LLM/3.Transformer/05-GPT系列与自回归生成.md` | [NEW] |
| 6 | `LLM/3.Transformer/06-Scaling-Laws.md` | [NEW] |

### 批次 4：大模型工程化实践

| # | 文件 | 类型 |
|---|------|------|
| 1 | `LLM/4.大模型工程化实践/01-Prompt-Engineering.md` | [NEW] |
| 2 | `LLM/4.大模型工程化实践/02-RAG检索增强生成.md` | [NEW] |
| 3 | `LLM/4.大模型工程化实践/03-Fine-tuning(LoRA-QLoRA).md` | [NEW] |
| 4 | `LLM/4.大模型工程化实践/04-Agent与工具调用.md` | [NEW] |
| 5 | `LLM/4.大模型工程化实践/05-对齐技术(RLHF-DPO).md` | [NEW] |
| 6 | `LLM/4.大模型工程化实践/06-推理优化与部署.md` | [NEW] |

### 批次 5：论文精读 + 收尾

| # | 文件 | 类型 |
|---|------|------|
| 1 | `LLM/papers/Attention-Is-All-You-Need.md` | [NEW] |
| 2 | `LLM/papers/BERT.md` | [NEW] |
| 3 | `LLM/papers/GPT-series.md` | [NEW] |
| 4 | `LLM/papers/LoRA.md` | [NEW] |
| 5 | 更新 `implementation_plan.md` 进度 | [MODIFY] |

---

## User Review Required

> [!IMPORTANT]
> 请确认以下几点：

1. **执行范围**：本次是否先执行 **批次 1**（README + MOC + 机器学习 6 篇），还是希望一次性尽可能多做？
2. **内容深度**：每篇笔记大约 300-450 行（约 Golang 笔记的同等深度），包含数学推导 + 代码实现 + 思考题，是否合适？
3. **代码部分**：笔记中的代码示例使用 **Python + NumPy/PyTorch**，是否需要同时在 `code/` 子目录创建可运行的 `.py` 文件？
4. **空白文件**：`LLM/未命名.md` 是否可以删除？

## Open Questions

> [!WARNING]
> 你之前有使用 PyTorch 的经验（conversation history 中有 `torch_learning/tensor.py`），数学基础笔记中 **概率论 / 信息论** 需要写到什么深度？
> - 选项 A：面向应用的概要（够用即可，聚焦 ML 中直接用到的公式）
> - 选项 B：系统化推导（从基本概念出发，包含证明过程）
