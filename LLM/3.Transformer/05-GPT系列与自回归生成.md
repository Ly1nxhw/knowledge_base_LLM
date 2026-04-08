---
tags: [LLM, Transformer, GPT, 自回归, 语言模型, In-Context Learning]
aliases:
  - GPT系列与自回归生成
  - GPT
  - 自回归语言模型
  - In-Context Learning
  - 涌现能力
phase: 3
---

# 05 - GPT 系列与自回归生成

> **学习目标**：理解自回归语言模型的原理，追踪 GPT-1 到 GPT-4 的演进逻辑，掌握 In-Context Learning 和涌现能力等关键概念，了解解码策略。

> [!info] 🔗 关联知识
> - Transformer Decoder 结构 $\to$ [[02-Transformer架构全解]]
> - 因果掩码 $\to$ [[01-注意力机制详解]]
> - 位置编码（GPT-2 用 Learned PE，LLaMA 用 RoPE）$\to$ [[03-位置编码]]
> - BERT 的双向方式 $\to$ [[04-BERT与预训练]]
> - Scaling Laws $\to$ [[06-Scaling-Laws]]
> - RLHF 对齐 $\to$ [[../4.大模型工程化实践/05-对齐技术(RLHF-DPO)]]

---

## 一、自回归语言模型

### 1.1 核心思想

给定前面的 token，预测下一个 token：

$$P(x_1, x_2, \ldots, x_T) = \prod_{t=1}^{T} P(x_t | x_1, \ldots, x_{t-1})$$

训练目标：最大化下一个 token 的预测概率（等价于最小化交叉熵损失）。

$$\mathcal{L} = -\sum_{t=1}^{T} \log P(x_t | x_{<t})$$

### 1.2 为什么自回归能学到语言？

预测下一个词需要理解：
- **语法**："I am" 后面大概率接动名词或形容词
- **语义**："The capital of France is" → "Paris"
- **逻辑**：推理题需要理解前提和推理规则
- **常识**："水烧到100度会" → "沸腾"

下一词预测是一个**压缩问题**，模型必须建立世界模型才能准确预测。

---

## 二、GPT 系列演进

### 2.1 GPT-1：预训练+微调

| 属性 | 值 |
|------|-----|
| 参数量 | 117M |
| 层数 | 12 |
| 训练数据 | BooksCorpus (~5GB) |
| 位置编码 | Learned |

**贡献**：证明了 Decoder-only 预训练 + 微调在多个 NLP 任务上的有效性。

### 2.2 GPT-2：零样本泛化

| 属性 | 值 |
|------|-----|
| 参数量 | 1.5B |
| 训练数据 | WebText (~40GB) |
| 最大长度 | 1024 |

**关键发现**：
- 足够大的语言模型可以在**零样本 (Zero-shot)** 下完成任务
- 无需微调，用自然语言描述任务即可
- 例：`"Translate English to French: cheese →"` → `"fromage"`

### 2.3 GPT-3：In-Context Learning

| 属性 | 值 |
|------|-----|
| 参数量 | 175B |
| 层数 | 96 |
| 隐藏维度 | 12288 |
| 注意力头 | 96 |
| 训练数据 | ~570GB（过滤后） |
| 训练 token 数 | ~300B |

**In-Context Learning (ICL)**：

模型通过 prompt 中的示例"学习"任务，**无需更新参数**：

```
输入:
  amazing → positive
  terrible → negative
  wonderful →

输出: positive
```

| 模式 | 说明 |
|------|------|
| **Zero-shot** | 只给任务描述，不给示例 |
| **One-shot** | 给 1 个示例 |
| **Few-shot** | 给 2-5 个示例 |

ICL 能力随模型规模增大而显著提升。

### 2.4 GPT-4：多模态与推理

| 属性 | 值（推测） |
|------|------------|
| 参数量 | 未公开（推测 MoE 架构，~1.8T 总参数） |
| 上下文窗口 | 8K / 32K / 128K |
| 模态 | 文本 + 图像输入 |

**关键进展**：
- 多模态理解（看图回答问题）
- 大幅提升的推理能力
- 通过 RLHF 显著改善对齐和安全性

---

## 三、关键概念

### 3.1 涌现能力 (Emergent Abilities)

某些能力在小模型中不存在，**只有模型规模超过某个阈值后才突然出现**：

| 能力 | 涌现阈值（约） | 说明 |
|------|---------------|------|
| Few-shot 算术 | ~13B | 三位数加法 |
| 思维链推理 | ~100B | Chain-of-Thought |
| 代码生成 | ~60B+ | 函数级代码 |

> 涌现的定义存在争议：可能是评估指标的非线性效应，而非能力的真正突变。

### 3.2 Decoder-only 为何成为主流

| 原因 | 说明 |
|------|------|
| **统一范式** | 所有任务都可以转化为"给定前文，生成后文" |
| **训练效率** | 每个 token 都贡献损失（BERT 只有 15% 的 mask 位置贡献） |
| **ICL 能力** | 自回归天然支持 few-shot prompt |
| **规模优势** | Scaling Laws 在 Decoder-only 上验证最充分 |

---

## 四、解码策略

训练完成后，模型输出的是下一个 token 的概率分布 $P(x_t | x_{<t})$。如何从分布中选择 token？

### 4.1 Greedy Decoding

每步选概率最高的 token：$x_t = \arg\max P(x_t | x_{<t})$

**缺点**：局部最优，生成结果单调重复。

### 4.2 Beam Search

维护 $k$ 条候选序列（beam），每步扩展并保留总分最高的 $k$ 条。

**缺点**：倾向生成高频、安全但无趣的文本。

### 4.3 Top-k Sampling

只从概率最高的 $k$ 个 token 中采样：

$$P'(x) = \begin{cases} P(x) / \sum_{x \in \text{top-}k} P(x) & \text{if } x \in \text{top-}k \\ 0 & \text{otherwise} \end{cases}$$

### 4.4 Top-p (Nucleus) Sampling

选择累积概率刚好超过 $p$ 的最小 token 集合：

$$\sum_{x \in V_p} P(x) \geq p$$

**优势**：动态调整候选集大小。分布尖锐时少选，平坦时多选。

### 4.5 Temperature

调整分布的"锐度"：

$$P(x_i) = \frac{\exp(z_i / \tau)}{\sum_j \exp(z_j / \tau)}$$

| $\tau$ | 效果 |
|--------|------|
| $< 1$ | 分布更尖锐，更确定性 |
| $= 1$ | 原始分布 |
| $> 1$ | 分布更平坦，更多样化 |

### 4.6 实践中的组合

常见组合：`temperature=0.7 + top_p=0.9`

---

## 五、代码实现：简易 GPT 推理

```python
import torch
import torch.nn.functional as F

def generate(model, tokenizer, prompt, max_new_tokens=50,
             temperature=0.8, top_p=0.9):
    input_ids = tokenizer.encode(prompt, return_tensors='pt')
    
    for _ in range(max_new_tokens):
        with torch.no_grad():
            logits = model(input_ids).logits[:, -1, :]  # 最后一个位置
        
        # Temperature
        logits = logits / temperature
        
        # Top-p filtering
        sorted_logits, sorted_idx = torch.sort(logits, descending=True)
        cumsum = torch.cumsum(F.softmax(sorted_logits, dim=-1), dim=-1)
        mask = cumsum - F.softmax(sorted_logits, dim=-1) >= top_p
        sorted_logits[mask] = float('-inf')
        
        # 采样
        probs = F.softmax(sorted_logits, dim=-1)
        next_token_in_sorted = torch.multinomial(probs, 1)
        next_token = sorted_idx.gather(-1, next_token_in_sorted)
        
        input_ids = torch.cat([input_ids, next_token], dim=-1)
        
        # 遇到 EOS 则停止
        if next_token.item() == tokenizer.eos_token_id:
            break
    
    return tokenizer.decode(input_ids[0])
```

---

## 六、常见问题

**Q1: GPT 如何"理解"任务？它真的在 In-Context Learning 中学习了吗？**

**A**: 仍有争议。一种观点认为 ICL 是隐式的贝叶斯推理：模型在预训练时见过类似模式，prompt 中的示例帮助它定位到正确的"任务空间"。另一种观点认为模型实际上在前向传播中执行了类似梯度下降的隐式优化。

**Q2: 为什么 GPT-3 有 175B 参数但推理时只需要前向传播？**

**A**: 所有知识都编码在参数中。推理 = 一次前向传播 = 矩阵乘法序列。不需要反向传播（那是训练用的）。计算量与参数量成正比，所以大模型推理慢。

**Q3: GPT 生成的文本可能不真实（幻觉），这是为什么？**

**A**: GPT 的目标是预测"最可能的下一个词"，而非"最真实的下一个词"。如果训练数据中某种说法出现频率高（即使不正确），模型也可能生成它。解决方案包括 RLHF 对齐、RAG 检索增强等。

---

## 七、关键要点总结

| 要点 | 内容 |
|------|------|
| 自回归 | $P(x_t \| x_{<t})$，预测下一个 token |
| GPT 演进 | 117M → 1.5B → 175B → ??? 规模持续扩大 |
| ICL | 通过 prompt 示例"学习"任务，无需更新参数 |
| 涌现能力 | 大模型独有的能力，规模是关键 |
| 解码策略 | Top-p + Temperature 是主流采样组合 |
| Decoder-only | 统一范式 + 训练高效 + ICL 能力，成为当前主流 |

---

## 导航
⬅️ [[04-BERT与预训练]] | ➡️ [[06-Scaling-Laws]] | 🏠 [[../README|主页]]
