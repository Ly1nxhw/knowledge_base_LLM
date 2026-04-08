---
tags:
  - LLM
  - MOC
  - 学习路线
  - index
aliases:
  - LLM 学习路线图
  - LLM 导航
  - LLM README
---

# LLM / AI 学习路线图

> **目标**：从数学基础到大模型工程化，构建从理论到实践的完整 AI 能力栈。
> 最终能够独立完成模型训练、微调、部署，并设计基于 LLM 的智能应用系统。

## 学习路线总览

```
Phase 1 (W1-6)        Phase 2 (W7-12)       Phase 3 (W13-18)      Phase 4 (W19-24)
┌──────────────┐      ┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│  机器学习基础  │ ──▶  │  神经网络     │ ──▶  │  Transformer  │ ──▶  │  大模型工程化  │
│  数学/统计    │      │  MLP/CNN/RNN │      │  Attention   │      │  RAG/Agent   │
│  回归/分类    │      │  PyTorch     │      │  BERT/GPT    │      │  LoRA/RLHF   │
│  集成学习     │      │  反向传播     │      │  从零实现     │      │  部署优化     │
└──────────────┘      └──────────────┘      └──────────────┘      └──────────────┘
       ▲                                                                  │
       │                     知识循环：实践反哺理论                          │
       └──────────────────────────────────────────────────────────────────┘
```

---

## 📐 Phase 1 — 机器学习基础

| # | 笔记 | 核心概念 |
|---|------|---------|
| 00 | [[00-数学基础(线代+概率+信息论)]] | 向量空间、矩阵分解、概率分布、贝叶斯、KL 散度、交叉熵 |
| 01 | [[01-线性回归与梯度下降]] | 最小二乘法、正规方程、BGD/SGD/Mini-batch、学习率、收敛性 |
| 02 | [[02-逻辑回归与分类]] | Sigmoid、交叉熵损失、最大似然、多分类（Softmax）、决策边界 |
| 03 | [[03-SVM与核方法]] | 最大间隔、对偶问题、KKT 条件、核技巧、SMO 算法 |
| 04 | [[04-决策树与集成学习]] | ID3/C4.5/CART、信息增益、Bagging/Boosting、Random Forest、XGBoost |
| 05 | [[05-模型评估与选择]] | 偏差-方差、交叉验证、ROC/AUC、正则化（L1/L2）、特征工程 |

**🛠️ 工程实践**：
- NumPy 手写线性回归 / 逻辑回归
- Scikit-learn 完成 3 个经典 ML Pipeline
- 搭建 Jupyter 实验环境

---

## 🧠 Phase 2 — 神经网络

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-前馈网络与反向传播]] | 万能近似、计算图、链式法则、反向传播推导、梯度消失/爆炸 |
| 02 | [[02-激活函数与初始化]] | Sigmoid/ReLU/GELU/SiLU、Xavier/He/Kaiming、BatchNorm/LayerNorm |
| 03 | [[03-CNN卷积神经网络]] | 卷积运算、池化、感受野、LeNet→AlexNet→VGG→ResNet、特征可视化 |
| 04 | [[04-RNN与LSTM]] | 时间展开、BPTT、LSTM 门控、GRU、Seq2Seq、Teacher Forcing |
| 05 | [[05-正则化与优化器]] | Dropout、Weight Decay、SGD+Momentum、Adam/AdamW、学习率调度 |

**🛠️ 工程实践**：
- PyTorch 从零实现 MLP（MNIST）
- CNN 图像分类器（CIFAR-10）
- 手写 Self-Attention 模块
- 训练最佳实践（DataLoader、混合精度、TensorBoard）

---

## ⚡ Phase 3 — Transformer

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-注意力机制详解]] | Bahdanau/Luong Attention、Self-Attention、Multi-Head、QKV 矩阵 |
| 02 | [[02-Transformer架构全解]] | Encoder-Decoder、残差连接、LayerNorm、FFN、Mask 机制 |
| 03 | [[03-位置编码]] | 正弦位置编码、可学习编码、RoPE、ALiBi、相对位置编码 |
| 04 | [[04-BERT与预训练]] | 双向编码器、MLM/NSP、微调范式、BERT 变体（RoBERTa/ALBERT） |
| 05 | [[05-GPT系列与自回归生成]] | 因果注意力、GPT-1→4 演进、InstructGPT、涌现能力 |
| 06 | [[06-Scaling-Laws]] | 幂律关系、Chinchilla 法则、计算最优、损失预测 |

**🛠️ 项目**：从零实现 GPT
- 完整 Transformer Decoder
- 字符级/词级语言模型训练
- Top-k / Top-p 采样
- Attention 权重可视化

---

## 🚀 Phase 4 — 大模型工程化实践

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-Prompt-Engineering]] | 零样本/少样本、CoT、Self-Consistency、ReAct |
| 02 | [[02-RAG检索增强生成]] | 向量数据库、Embedding、检索策略、Chunk、Rerank |
| 03 | [[03-Fine-tuning(LoRA-QLoRA)]] | 全参微调、PEFT、LoRA 数学原理、QLoRA、数据集构造 |
| 04 | [[04-Agent与工具调用]] | ReAct、Function Calling、LangChain/LlamaIndex、多 Agent |
| 05 | [[05-对齐技术(RLHF-DPO)]] | 奖励模型、PPO、DPO、Constitutional AI |
| 06 | [[06-推理优化与部署]] | KV Cache、Flash Attention、量化（GPTQ/AWQ）、vLLM、ONNX |

---

## 📄 论文精读

| 论文 | 笔记 | 核心贡献 |
|------|------|---------|
| Attention Is All You Need (2017) | [[Attention-Is-All-You-Need]] | Transformer 架构 |
| BERT (2018) | [[BERT]] | 双向预训练 |
| GPT Series (2018-2023) | [[GPT-series]] | 自回归生成范式 |
| LoRA (2021) | [[LoRA]] | 低秩适应微调 |

---

## 🔖 概念索引（按标签）

### 数学基础
- #线性代数 #概率论 #信息论 — [[00-数学基础(线代+概率+信息论)]]
- #梯度下降 #优化 — [[01-线性回归与梯度下降]]

### 经典机器学习
- #回归 #最小二乘 — [[01-线性回归与梯度下降]]
- #分类 #逻辑回归 #Softmax — [[02-逻辑回归与分类]]
- #SVM #核方法 — [[03-SVM与核方法]]
- #决策树 #集成学习 #XGBoost — [[04-决策树与集成学习]]
- #评估 #正则化 — [[05-模型评估与选择]]

### 神经网络
- #MLP #反向传播 — [[01-前馈网络与反向传播]]
- #激活函数 #初始化 — [[02-激活函数与初始化]]
- #CNN #卷积 #ResNet — [[03-CNN卷积神经网络]]
- #RNN #LSTM #GRU — [[04-RNN与LSTM]]
- #Dropout #Adam #优化器 — [[05-正则化与优化器]]

### Transformer & LLM
- #Attention #Self-Attention — [[01-注意力机制详解]]
- #Transformer — [[02-Transformer架构全解]]
- #位置编码 #RoPE — [[03-位置编码]]
- #BERT #预训练 — [[04-BERT与预训练]]
- #GPT #自回归 — [[05-GPT系列与自回归生成]]
- #Scaling-Laws — [[06-Scaling-Laws]]

### 工程化
- #Prompt — [[01-Prompt-Engineering]]
- #RAG #检索增强 — [[02-RAG检索增强生成]]
- #LoRA #微调 — [[03-Fine-tuning(LoRA-QLoRA)]]
- #Agent #Function-Calling — [[04-Agent与工具调用]]
- #RLHF #DPO #对齐 — [[05-对齐技术(RLHF-DPO)]]
- #推理优化 #部署 — [[06-推理优化与部署]]

---

## 💻 代码实战

| # | 笔记 | 内容 |
|---|------|------|
| 01 | [[01-ML基础实战]] | 从零实现梯度下降/逻辑回归、sklearn 模型对比、交叉验证、决策边界可视化 |
| 02 | [[02-神经网络实战]] | NumPy 手写 MLP、PyTorch MNIST（MLP+CNN）、优化器对比实验 |
| 03 | [[03-Transformer实战]] | 从零实现 Multi-Head Attention、Mini GPT 字符级语言模型、注意力/PE 可视化 |
| 04 | [[04-LLM工程实战]] | Prompt 批量测试、CoT 对比、完整 RAG Pipeline、LoRA 微调、Function Calling Agent、量化对比、vLLM 部署 |

---

## 推荐资源

| 类型 | 资源 | 说明 |
|------|------|------|
| 📖 课程 | 吴恩达 Machine Learning Specialization | ML 基础入门 |
| 📖 课程 | Stanford CS231n (CV) / CS224n (NLP) | 视觉 / 自然语言处理 |
| 📖 书籍 | 《动手学深度学习》(d2l.ai) | 理论 + 实践并重 |
| 📖 书籍 | 《统计学习方法》(李航) | ML 数学严谨推导 |
| 📖 书籍 | 《深度学习》(花书/Goodfellow) | DL 理论经典 |
| 🎥 视频 | Andrej Karpathy "Let's build GPT" | 从零手写 GPT |
| 🔧 项目 | [nanoGPT](https://github.com/karpathy/nanoGPT) | 极简 GPT 实现 |
| 🔧 项目 | [minbpe](https://github.com/karpathy/minbpe) | 极简 BPE 分词器 |
| 📄 论文 | Attention Is All You Need | Transformer 原文 |
| 📄 论文 | LoRA: Low-Rank Adaptation | 参数高效微调 |

---

## 当前进度

- [x] Phase 1：机器学习基础
- [x] Phase 2：神经网络
- [x] Phase 3：Transformer
- [x] Phase 4：大模型工程化实践
- [x] 论文精读（4 篇）
- [x] 代码实战（4 篇）
