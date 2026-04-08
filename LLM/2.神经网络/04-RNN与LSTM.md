---
tags: [LLM, 神经网络, RNN, LSTM, GRU, 序列建模]
aliases:
  - RNN与LSTM
  - 循环神经网络
  - 长短期记忆网络
  - GRU
phase: 2
---

# 04 - 循环神经网络与 LSTM

> **学习目标**：理解 RNN 如何建模序列数据，掌握梯度消失/爆炸问题的成因，深入理解 LSTM 门控机制的数学原理，了解 GRU 简化变体。

> [!info] 🔗 关联知识
> - 反向传播基础 $\to$ [[01-前馈网络与反向传播]]
> - 激活函数选择 $\to$ [[02-激活函数与初始化]]
> - 注意力机制（替代方案）$\to$ [[../3.Transformer/01-注意力机制详解]]
> - Transformer 如何取代 RNN $\to$ [[../3.Transformer/02-Transformer架构全解]]

---

## 一、为什么需要循环神经网络

### 1.1 序列数据的特殊性

文本、语音、时间序列等数据有两个关键特征：

| 特征 | 说明 | 示例 |
|------|------|------|
| **顺序依赖** | 当前元素的含义取决于上下文 | "苹果"在"吃苹果"和"苹果公司"中含义不同 |
| **变长输入** | 不同样本长度不一 | 句子可能 5 个词或 50 个词 |

MLP 无法处理这些问题：
- 输入维度固定，无法处理变长序列
- 全连接结构不具备"记忆"能力，无法捕捉时序关系

### 1.2 RNN 的核心思想

**共享权重 + 隐状态传递**：同一组参数在每个时间步复用，隐藏状态充当"记忆"载体。

```
x₁ → [RNN Cell] → h₁ → [RNN Cell] → h₂ → [RNN Cell] → h₃
         ↑                    ↑                    ↑
        x₁                  x₂                  x₃
```

每个时间步共享同一个 RNN Cell（同一套参数 $W_h, W_x, b$）。

---

## 二、RNN 前向传播

### 2.1 基本公式

在时间步 $t$：

$$h_t = \tanh(W_h h_{t-1} + W_x x_t + b_h)$$

$$\hat{y}_t = \text{softmax}(W_y h_t + b_y)$$

| 符号 | 维度 | 含义 |
|------|------|------|
| $x_t$ | $(d, 1)$ | 第 $t$ 步输入 |
| $h_t$ | $(n_h, 1)$ | 隐藏状态（"记忆"） |
| $W_x$ | $(n_h, d)$ | 输入→隐藏 权重 |
| $W_h$ | $(n_h, n_h)$ | 隐藏→隐藏 权重 |
| $W_y$ | $(V, n_h)$ | 隐藏→输出 权重 |

**参数共享**：$W_h, W_x, W_y$ 在所有时间步相同，这使得 RNN 能处理任意长度的序列。

### 2.2 BPTT：穿越时间的反向传播

RNN 的反向传播沿时间轴展开，称为 **Backpropagation Through Time (BPTT)**。

总损失为所有时间步损失之和：

$$\mathcal{L} = \sum_{t=1}^{T} \mathcal{L}_t$$

对 $W_h$ 的梯度需要沿时间链式求导：

$$\frac{\partial \mathcal{L}_t}{\partial W_h} = \sum_{k=1}^{t} \frac{\partial \mathcal{L}_t}{\partial h_t} \cdot \left(\prod_{j=k+1}^{t} \frac{\partial h_j}{\partial h_{j-1}}\right) \cdot \frac{\partial h_k}{\partial W_h}$$

关键项是连乘 $\prod_{j=k+1}^{t} \frac{\partial h_j}{\partial h_{j-1}}$，这正是梯度消失/爆炸的根源。

---

## 三、梯度消失与梯度爆炸

### 3.1 问题分析

由 $h_t = \tanh(W_h h_{t-1} + \cdots)$，可得：

$$\frac{\partial h_t}{\partial h_{t-1}} = \text{diag}(\tanh'(\cdot)) \cdot W_h$$

其中 $\tanh'(z) = 1 - \tanh^2(z) \in (0, 1]$。

连乘 $T - k$ 次后：

| 情况 | 条件 | 后果 |
|------|------|------|
| **梯度消失** | $\|W_h\|$ 较小或 $\tanh'$ 饱和 | 连乘趋近 0，远距离梯度几乎为零 |
| **梯度爆炸** | $\|W_h\|$ 的最大特征值 $> 1$ | 连乘指数增长，训练发散 |

### 3.2 直观理解

考虑句子："**那个**在很多年前从北京搬到上海的**男孩**会说三种语言"

RNN 需要将 "那个" 的信息传递到 "男孩"，中间经过多个时间步。梯度消失导致网络无法学到这种长距离依赖。

### 3.3 缓解方法

| 方法 | 针对问题 | 做法 |
|------|----------|------|
| **梯度裁剪** | 梯度爆炸 | $\mathbf{g} \leftarrow \frac{\text{threshold}}{\|\mathbf{g}\|} \mathbf{g}$，当 $\|\mathbf{g}\| > \text{threshold}$ |
| **门控机制** | 梯度消失 | LSTM / GRU，用门控制信息流 |
| **正交初始化** | 两者 | 将 $W_h$ 初始化为正交矩阵，特征值为 1 |

---

## 四、LSTM：长短期记忆网络

### 4.1 核心设计

LSTM 引入了 **细胞状态 $C_t$**（Cell State）作为独立的"长期记忆"通道，通过三个门控制信息的写入、保留和读出。

```
        ┌─── 遗忘门 f ──── 保留多少旧记忆？
        │
C_{t-1} ──→ × ──→ + ──→ C_t ──→
              ↑      ↑        ↓
        ┌─── 输入门 i ──── 写入多少新信息？
        │                     │
        │              ┌── 输出门 o ── 输出多少记忆？
        │              │
h_{t-1}, x_t ──→ [各门计算] ──→ h_t
```

### 4.2 数学公式

**三个门（Sigmoid 输出 0~1，控制信息比例）**：

$$f_t = \sigma(W_f [h_{t-1}, x_t] + b_f) \quad \text{（遗忘门）}$$

$$i_t = \sigma(W_i [h_{t-1}, x_t] + b_i) \quad \text{（输入门）}$$

$$o_t = \sigma(W_o [h_{t-1}, x_t] + b_o) \quad \text{（输出门）}$$

**候选记忆（tanh 生成新信息）**：

$$\tilde{C}_t = \tanh(W_C [h_{t-1}, x_t] + b_C)$$

**细胞状态更新**：

$$C_t = f_t \odot C_{t-1} + i_t \odot \tilde{C}_t$$

**隐藏状态输出**：

$$h_t = o_t \odot \tanh(C_t)$$

### 4.3 为什么 LSTM 能缓解梯度消失

关键在细胞状态的更新方式：

$$C_t = f_t \odot C_{t-1} + i_t \odot \tilde{C}_t$$

对 $C_{t-1}$ 求导：

$$\frac{\partial C_t}{\partial C_{t-1}} = f_t + \cdots$$

- 当遗忘门 $f_t \approx 1$ 时，梯度可以近乎无损地通过，不存在连乘衰减
- 这是一条"梯度高速公路"，类似 ResNet 的跳跃连接

### 4.4 各门的直觉理解

| 门 | 功能 | 比喻 |
|----|------|------|
| **遗忘门 $f_t$** | 决定丢弃哪些旧信息 | 读到新主语时，遗忘旧主语的性别信息 |
| **输入门 $i_t$** | 决定写入哪些新信息 | 遇到重要新信息时打开，忽略噪声时关闭 |
| **输出门 $o_t$** | 决定当前输出什么 | 下一个词是动词时，输出主语的单复数信息 |

---

## 五、GRU：门控循环单元

GRU 是 LSTM 的简化版本，将三个门合并为两个，参数量减少约 25%。

### 5.1 公式

$$z_t = \sigma(W_z [h_{t-1}, x_t] + b_z) \quad \text{（更新门，融合了遗忘门和输入门）}$$

$$r_t = \sigma(W_r [h_{t-1}, x_t] + b_r) \quad \text{（重置门）}$$

$$\tilde{h}_t = \tanh(W_h [r_t \odot h_{t-1}, x_t] + b_h)$$

$$h_t = (1 - z_t) \odot h_{t-1} + z_t \odot \tilde{h}_t$$

### 5.2 LSTM vs GRU

| 维度 | LSTM | GRU |
|------|------|-----|
| **门数量** | 3（遗忘、输入、输出） | 2（更新、重置） |
| **状态** | 双状态（$C_t$ + $h_t$） | 单状态（$h_t$） |
| **参数量** | $4 \times [(n_h + d) \times n_h + n_h]$ | $3 \times [(n_h + d) \times n_h + n_h]$ |
| **性能** | 长序列通常更优 | 短序列/小数据集上表现相当 |
| **训练速度** | 较慢 | 较快 |

---

## 六、PyTorch 实现

```python
import torch
import torch.nn as nn

# ===== 单层 LSTM =====
batch, seq_len, input_dim, hidden_dim = 4, 10, 8, 16

lstm = nn.LSTM(input_size=input_dim, hidden_size=hidden_dim,
               num_layers=1, batch_first=True)

x = torch.randn(batch, seq_len, input_dim)
# h0, c0: (num_layers, batch, hidden_dim)
h0 = torch.zeros(1, batch, hidden_dim)
c0 = torch.zeros(1, batch, hidden_dim)

output, (hn, cn) = lstm(x, (h0, c0))
# output: (batch, seq_len, hidden_dim)  — 每个时间步的 h_t
# hn:     (1, batch, hidden_dim)        — 最后一步的 h_T
# cn:     (1, batch, hidden_dim)        — 最后一步的 C_T

print(f"output shape: {output.shape}")  # [4, 10, 16]
print(f"hn shape: {hn.shape}")          # [1, 4, 16]

# ===== 双向 LSTM + 序列分类 =====
class TextClassifier(nn.Module):
    def __init__(self, vocab_size, embed_dim, hidden_dim, num_classes):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, embed_dim)
        self.lstm = nn.LSTM(embed_dim, hidden_dim, num_layers=2,
                            batch_first=True, bidirectional=True,
                            dropout=0.3)
        # 双向 → hidden_dim * 2
        self.fc = nn.Linear(hidden_dim * 2, num_classes)

    def forward(self, x):
        emb = self.embedding(x)               # (B, T, embed_dim)
        output, (hn, _) = self.lstm(emb)      # hn: (4, B, hidden_dim)
        # 拼接双向最后一层的 forward/backward
        hn_cat = torch.cat([hn[-2], hn[-1]], dim=1)  # (B, hidden_dim*2)
        return self.fc(hn_cat)                 # (B, num_classes)

model = TextClassifier(vocab_size=5000, embed_dim=64,
                       hidden_dim=128, num_classes=3)
dummy = torch.randint(0, 5000, (4, 20))       # batch=4, seq_len=20
logits = model(dummy)
print(f"logits shape: {logits.shape}")         # [4, 3]
```

---

## 七、常见问题

**Q1: RNN 展开后是一个很深的网络，为什么不直接用深层 MLP？**

**A**: RNN 的关键在于**参数共享**。所有时间步用同一套权重，参数量与序列长度无关；而 MLP 需要为每个位置设独立参数，长序列参数量不可控，且无法泛化到训练时未见的长度。

**Q2: 梯度裁剪是裁剪单个参数还是整体范数？**

**A**: 通常裁剪**全局范数**（所有参数梯度拼成一个向量算 L2 范数）。PyTorch 中：
```python
torch.nn.utils.clip_grad_norm_(model.parameters(), max_norm=5.0)
```

**Q3: 现在还需要学 LSTM 吗？Transformer 不是已经取代了它？**

**A**: Transformer 在大多数 NLP 任务上确实取代了 LSTM，但 LSTM 仍有价值：
1. **理解门控思想**：Transformer 中的门控机制（如 GLU）源于此
2. **小数据/流式场景**：LSTM 参数少、推理时可逐步处理，适合边缘设备
3. **面试高频考点**：梯度消失的分析、门控机制的设计动机

---

## 八、关键要点总结

| 要点 | 内容 |
|------|------|
| RNN 核心 | 权重共享 + 隐状态传递，处理变长序列 |
| BPTT | 沿时间展开的反向传播，梯度涉及矩阵连乘 |
| 梯度消失 | $W_h$ 连乘导致远距离梯度趋零，无法学长距离依赖 |
| LSTM 关键 | 细胞状态 $C_t$ 提供梯度高速公路，三门控制信息流 |
| GRU | LSTM 简化版，两个门，性能相当但参数更少 |

---

## 导航
⬅️ [[03-CNN卷积神经网络]] | ➡️ [[05-正则化与优化器]] | 🏠 [[../README|主页]]
