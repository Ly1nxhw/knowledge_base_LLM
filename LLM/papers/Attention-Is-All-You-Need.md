---
tags: [LLM, 论文精读, Transformer, Attention, Google]
aliases:
  - Attention Is All You Need
  - Transformer 原论文
  - Vaswani et al. 2017
phase: 3
---

# 论文精读：Attention Is All You Need

> **论文信息**
> - **作者**: Vaswani, Shazeer, Parmar, Uszkoreit, Jones, Gomez, Kaiser, Polosukhin
> - **机构**: Google Brain / Google Research
> - **发表**: NeurIPS 2017
> - **引用**: 100,000+ (截至 2024)

> [!info] 🔗 关联笔记
> - [[../3.Transformer/01-注意力机制详解]]
> - [[../3.Transformer/02-Transformer架构全解]]
> - [[../3.Transformer/03-位置编码]]

---

## 一、核心贡献

**提出 Transformer 架构**：完全基于注意力机制，抛弃 RNN 和 CNN，在机器翻译任务上取得 SOTA，同时训练速度大幅提升。

---

## 二、解决的问题

| 问题 | 之前方案的局限 |
|------|---------------|
| 长距离依赖 | RNN 的梯度消失使其难以捕捉远距离关系 |
| 训练并行化 | RNN 必须逐步计算，无法并行 |
| 计算效率 | CNN 需要多层叠加才能覆盖全局感受野 |

---

## 三、关键设计

### 3.1 Scaled Dot-Product Attention

$$\text{Attention}(Q, K, V) = \text{softmax}\left(\frac{QK^\top}{\sqrt{d_k}}\right) V$$

- 缩放因子 $\sqrt{d_k}$ 防止大维度下点积过大导致 softmax 梯度消失

### 3.2 Multi-Head Attention

$$\text{MultiHead}(Q, K, V) = \text{Concat}(\text{head}_1, \ldots, \text{head}_h) W^O$$

- 8 个头，每个头 $d_k = d_v = 64$，总维度 $d_{\text{model}} = 512$
- 不同头关注不同类型的关系

### 3.3 Encoder-Decoder 架构

- **Encoder**: 6 层，每层 = Self-Attention + FFN + 残差 + LayerNorm
- **Decoder**: 6 层，每层 = Masked Self-Attention + Cross-Attention + FFN

### 3.4 Position-wise FFN

$$\text{FFN}(x) = \text{ReLU}(xW_1 + b_1)W_2 + b_2$$

隐藏层维度 $d_{ff} = 2048$（4 倍 $d_{\text{model}}$）。

### 3.5 正弦位置编码

$$PE_{(pos, 2i)} = \sin(pos / 10000^{2i/d}), \quad PE_{(pos, 2i+1)} = \cos(pos / 10000^{2i/d})$$

---

## 四、实验结果

| 任务 | 数据集 | BLEU | 之前 SOTA |
|------|--------|------|-----------|
| EN→DE 翻译 | WMT 2014 | **28.4** | 26.4 |
| EN→FR 翻译 | WMT 2014 | **41.0** | 40.5 |

训练成本：8 P100 GPU × 3.5 天（EN→DE），远少于当时的 RNN 模型。

---

## 五、深远影响

| 影响 | 说明 |
|------|------|
| 统一架构 | 几乎所有现代 NLP/CV/多模态模型都基于 Transformer |
| BERT | Encoder-only → 理解任务 |
| GPT | Decoder-only → 生成任务 |
| ViT | Transformer 进入计算机视觉 |
| 大模型时代 | Scaling Laws 在 Transformer 上验证 → GPT-3/4, LLaMA 等 |

---

## 六、论文的局限（后续改进）

| 局限 | 后续工作 |
|------|----------|
| $O(n^2)$ 注意力复杂度 | Flash Attention, 线性注意力 |
| 固定位置编码 | RoPE, ALiBi（更好的外推能力） |
| Post-Norm 训练不稳定 | Pre-Norm（GPT-2+） |
| ReLU FFN | GELU → SwiGLU（LLaMA） |

---

## 七、训练细节与消融实验

### 训练配置

| 配置 | 值 |
|------|---|
| 优化器 | Adam（$\beta_1=0.9, \beta_2=0.98, \epsilon=10^{-9}$） |
| 学习率 | Warmup 4000 步后按 $d_{model}^{-0.5} \cdot \min(step^{-0.5}, step \cdot warmup^{-1.5})$ 衰减 |
| Dropout | 0.1（残差、注意力权重、Embedding） |
| Label Smoothing | $\epsilon_{ls} = 0.1$（牺牲 PPL 提升 BLEU/Acc） |

### 消融实验关键结论

- **头数**：$h=8$ 最优，$h=1$ 明显下降（单头无法捕获多种注意力模式）
- **$d_k$ 过大**：点积值增大 → Softmax 梯度消失 → 需要 $1/\sqrt{d_k}$ 缩放
- **FFN 维度**：$d_{ff} = 2048$ 足够，但 4096 更优
- **位置编码**：正弦 vs 可学习差异极小，但正弦可外推到更长序列

---

## 八、面试高频考点

**Q1: 为什么 Attention 要除以 $\sqrt{d_k}$？**

**A**: $Q$ 和 $K$ 的点积均值为 0，方差为 $d_k$。$d_k$ 大时点积值大，Softmax 输出趋近 one-hot，梯度接近零。除以 $\sqrt{d_k}$ 将方差归一到 1，保持 Softmax 梯度健康。

**Q2: Multi-Head Attention 的作用？**

**A**: 让模型在不同子空间关注不同类型的关系（如语法、语义、位置）。每个 head 独立做 Attention，结果拼接后线性投影。$h=8, d_k=64$ 总计算量与单头 $d_k=512$ 相同但效果更好。

**Q3: Transformer 为什么比 RNN 好？**

**A**: ① 并行化：Self-Attention 无序列依赖，可充分利用 GPU ② 长距离依赖：任意两个 token 距离为 $O(1)$（RNN 为 $O(n)$）③ 可扩展：Scaling Laws 在 Transformer 上验证有效。

---

## 导航
➡️ [[BERT]] | 🏠 [[../README|主页]]
