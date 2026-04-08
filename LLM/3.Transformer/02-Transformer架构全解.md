---
tags: [LLM, Transformer, Encoder-Decoder, FFN, LayerNorm, 残差连接]
aliases:
  - Transformer架构全解
  - Transformer
  - Encoder-Decoder
  - Feed-Forward Network
phase: 2
---

# 02 - Transformer 架构全解

> **学习目标**：完整理解 Transformer 的 Encoder-Decoder 架构，掌握每个子层（Multi-Head Attention、FFN、LayerNorm、残差连接）的作用与数据流，了解 Encoder-only / Decoder-only 变体。

> [!info] 🔗 关联知识
> - 注意力机制基础 $\to$ [[01-注意力机制详解]]
> - 位置编码 $\to$ [[03-位置编码]]
> - 残差连接（ResNet）$\to$ [[../2.神经网络/03-CNN卷积神经网络]]
> - LayerNorm vs BatchNorm $\to$ [[../2.神经网络/05-正则化与优化器]]
> - BERT（Encoder-only）$\to$ [[04-BERT与预训练]]
> - GPT（Decoder-only）$\to$ [[05-GPT系列与自回归生成]]

---

## 一、整体架构

原始论文 "Attention Is All You Need" 提出的 Encoder-Decoder 结构：

```
输入序列                                输出序列（右移一位）
   ↓                                        ↓
[Embedding + PE]                    [Embedding + PE]
   ↓                                        ↓
┌──────────────┐                   ┌──────────────────┐
│  Encoder ×N  │──── K, V ────→   │   Decoder ×N     │
│              │                   │                  │
│ Self-Attn    │                   │ Masked Self-Attn │
│ + FFN        │                   │ + Cross-Attn     │
│              │                   │ + FFN            │
└──────────────┘                   └──────────────────┘
                                           ↓
                                    [Linear + Softmax]
                                           ↓
                                      输出概率分布
```

**核心参数**（原论文配置）：

| 参数 | 值 | 含义 |
|------|-----|------|
| $N$ | 6 | Encoder/Decoder 层数 |
| $d_{\text{model}}$ | 512 | 模型维度 |
| $h$ | 8 | 注意力头数 |
| $d_k = d_v$ | 64 | 每头维度 ($d_{\text{model}} / h$) |
| $d_{ff}$ | 2048 | FFN 隐藏层维度 |

---

## 二、Encoder 层

每个 Encoder 层包含两个子层，每个子层都有**残差连接 + LayerNorm**：

### 2.1 子层结构

$$\text{output} = \text{LayerNorm}(x + \text{SubLayer}(x))$$

| 子层 | 操作 |
|------|------|
| **Sub-Layer 1** | Multi-Head Self-Attention |
| **Sub-Layer 2** | Position-wise Feed-Forward Network |

### 2.2 残差连接的作用

- 梯度可以跳过子层直接回传，缓解深层网络梯度消失
- 允许子层只学习"增量"信息，降低学习难度
- 与 ResNet 的 skip connection 同源

### 2.3 LayerNorm

对每个样本的特征维度做归一化（与 BatchNorm 不同）：

$$\text{LN}(x) = \gamma \odot \frac{x - \mu}{\sqrt{\sigma^2 + \epsilon}} + \beta$$

其中 $\mu, \sigma^2$ 在特征维度上计算（不跨 batch）。

**Pre-Norm vs Post-Norm**：

| 变体 | 公式 | 特点 |
|------|------|------|
| **Post-Norm**（原论文） | $\text{LN}(x + \text{SubLayer}(x))$ | 训练不稳定，需 warmup |
| **Pre-Norm**（现代主流） | $x + \text{SubLayer}(\text{LN}(x))$ | 训练更稳定，不依赖 warmup |

---

## 三、Feed-Forward Network (FFN)

### 3.1 结构

每个位置独立计算的两层全连接网络：

$$\text{FFN}(x) = \text{ReLU}(xW_1 + b_1)W_2 + b_2$$

- $W_1 \in \mathbb{R}^{d_{\text{model}} \times d_{ff}}$：升维（512 → 2048）
- $W_2 \in \mathbb{R}^{d_{ff} \times d_{\text{model}}}$：降维（2048 → 512）

### 3.2 作用

| 作用 | 说明 |
|------|------|
| **非线性变换** | Attention 本身是线性加权，FFN 提供非线性 |
| **特征交互** | 在高维空间中混合特征维度的信息 |
| **知识存储** | 研究表明 FFN 的参数编码了大量事实知识 |

### 3.3 现代变体

| 变体 | 公式 | 使用模型 |
|------|------|----------|
| **ReLU** | $\text{ReLU}(xW_1)W_2$ | 原始 Transformer |
| **GELU** | $\text{GELU}(xW_1)W_2$ | BERT, GPT-2 |
| **SwiGLU** | $(\text{Swish}(xW_1) \odot xW_3)W_2$ | LLaMA, PaLM |

SwiGLU 引入门控机制（$\odot xW_3$），效果更好但多一个参数矩阵。

---

## 四、Decoder 层

Decoder 有三个子层：

### 4.1 Masked Multi-Head Self-Attention

与 Encoder 的 Self-Attention 相同，但添加**因果掩码 (Causal Mask)**：

$$\text{mask}_{ij} = \begin{cases} 0 & j \leq i \\ -\infty & j > i \end{cases}$$

确保位置 $i$ 只能关注 $\leq i$ 的位置，实现自回归特性。

### 4.2 Cross-Attention（交叉注意力）

**Q 来自 Decoder，K 和 V 来自 Encoder 的输出**：

$$\text{CrossAttn} = \text{Attention}(Q_{\text{dec}}, K_{\text{enc}}, V_{\text{enc}})$$

这是 Decoder "读取"编码器信息的唯一通道。

### 4.3 FFN

与 Encoder 中的 FFN 结构相同。

---

## 五、三种架构变体

| 变体 | 结构 | 注意力类型 | 代表模型 | 典型任务 |
|------|------|-----------|----------|----------|
| **Encoder-only** | 只有 Encoder | 双向 Self-Attention | BERT | 分类、NER、句子理解 |
| **Decoder-only** | 只有 Decoder | 因果 Self-Attention | GPT | 文本生成、对话 |
| **Encoder-Decoder** | 完整结构 | 双向 + 因果 + 交叉 | T5, BART | 翻译、摘要 |

> 当前大模型主流是 **Decoder-only**（GPT 系列、LLaMA、Claude 等），因为自回归生成的统一范式可以处理几乎所有任务。

---

## 六、数据流完整追踪

以翻译任务"我喜欢猫 → I like cats"为例：

```
Encoder 侧：
"我 喜欢 猫" → Token IDs → Embedding + PE
  → Encoder Layer 1 (Self-Attn → FFN)
  → Encoder Layer 2 ...
  → ... Layer N → enc_output (3, 512)

Decoder 侧（训练时，Teacher Forcing）：
"<BOS> I like" → Token IDs → Embedding + PE
  → Decoder Layer 1:
      Masked Self-Attn (只看已生成的)
    → Cross-Attn (Q=dec, K=V=enc_output)
    → FFN
  → ... Layer N → dec_output (3, 512)
  → Linear(512, vocab_size) → Softmax → 预测 "I like cats"
```

---

## 七、PyTorch 实现核心组件

```python
import torch
import torch.nn as nn
import math

class TransformerEncoderLayer(nn.Module):
    def __init__(self, d_model=512, nhead=8, d_ff=2048, dropout=0.1):
        super().__init__()
        self.self_attn = nn.MultiheadAttention(d_model, nhead,
                                                dropout=dropout,
                                                batch_first=True)
        self.ffn = nn.Sequential(
            nn.Linear(d_model, d_ff),
            nn.ReLU(),
            nn.Dropout(dropout),
            nn.Linear(d_ff, d_model)
        )
        self.norm1 = nn.LayerNorm(d_model)
        self.norm2 = nn.LayerNorm(d_model)
        self.dropout = nn.Dropout(dropout)

    def forward(self, x, src_mask=None):
        # Sub-Layer 1: Self-Attention + Residual + LayerNorm (Post-Norm)
        attn_out, _ = self.self_attn(x, x, x, attn_mask=src_mask)
        x = self.norm1(x + self.dropout(attn_out))
        # Sub-Layer 2: FFN + Residual + LayerNorm
        ffn_out = self.ffn(x)
        x = self.norm2(x + self.dropout(ffn_out))
        return x

# 测试
layer = TransformerEncoderLayer()
x = torch.randn(2, 10, 512)  # batch=2, seq_len=10
out = layer(x)
print(f"output shape: {out.shape}")  # [2, 10, 512]
```

---

## 八、常见问题

**Q1: 为什么 Transformer 不需要 RNN 就能处理序列？**

**A**: 两个关键设计：
1. **Self-Attention** 让每个位置直接关注所有其他位置，取代 RNN 的逐步传递
2. **位置编码** 注入顺序信息，弥补注意力本身的置换不变性

**Q2: Pre-Norm 和 Post-Norm 哪个更好？**

**A**: Pre-Norm 训练更稳定（梯度流更顺畅），是当前大模型的主流选择（GPT-3、LLaMA 均使用 Pre-Norm）。Post-Norm 理论上最终性能可能略优，但需要精细的 warmup。

**Q3: FFN 的隐藏层维度为什么是 $4 \times d_{\text{model}}$？**

**A**: 经验性的设计选择。更大的 FFN 增加模型容量（尤其是知识存储能力）。SwiGLU 变体中通常用 $\frac{8}{3} d_{\text{model}}$ 以保持参数量一致。

---

## 九、关键要点总结

| 要点 | 内容 |
|------|------|
| 整体结构 | Encoder-Decoder，每层 = Attention + FFN + 残差 + LN |
| Encoder | 双向 Self-Attention，看到完整输入 |
| Decoder | 因果 Self-Attention + Cross-Attention + FFN |
| FFN | 位置独立的两层 MLP，提供非线性和知识存储 |
| 架构变体 | Encoder-only (BERT) / Decoder-only (GPT) / Full (T5) |
| Pre-Norm | 现代大模型标配，训练更稳定 |

---

## 导航
⬅️ [[01-注意力机制详解]] | ➡️ [[03-位置编码]] | 🏠 [[../README|主页]]
