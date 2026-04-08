---
tags: [LLM, Transformer, BERT, 预训练, MLM, NSP, 迁移学习]
aliases:
  - BERT与预训练
  - BERT
  - Masked Language Model
  - 预训练微调范式
phase: 3
---

# 04 - BERT 与预训练

> **学习目标**：理解"预训练-微调"范式的革命性意义，掌握 BERT 的双向编码架构和 MLM/NSP 预训练任务，了解 BERT 家族的演进。

> [!info] 🔗 关联知识
> - Transformer Encoder 结构 $\to$ [[02-Transformer架构全解]]
> - Self-Attention $\to$ [[01-注意力机制详解]]
> - GPT 的自回归方式 $\to$ [[05-GPT系列与自回归生成]]
> - Fine-tuning 技术 $\to$ [[../4.大模型工程化实践/03-Fine-tuning(LoRA-QLoRA)]]

---

## 一、预训练-微调范式

### 1.1 传统方法的问题

| 阶段 | 传统方法 | 问题 |
|------|----------|------|
| 特征提取 | Word2Vec / GloVe 静态词向量 | "bank"在所有上下文中向量相同 |
| 模型训练 | 从头训练任务特定模型 | 标注数据昂贵，小数据集过拟合 |

### 1.2 预训练-微调的核心思想

```
大规模无标注语料                 少量标注数据
      ↓                              ↓
[预训练：学习语言通用知识]    [微调：适配具体任务]
      ↓                              ↓
  通用语言模型  ──────→  任务特定模型
```

- **预训练**：在海量文本上学习语法、语义、常识等通用语言知识
- **微调**：在少量标注数据上适配下游任务（分类、NER、QA 等）

**关键洞察**：语言知识是通用的，可以跨任务迁移。

---

## 二、BERT 的架构

### 2.1 基本配置

BERT = **Bidirectional Encoder Representations from Transformers**

| 配置 | BERT-Base | BERT-Large |
|------|-----------|------------|
| 层数 $L$ | 12 | 24 |
| 隐藏维度 $d$ | 768 | 1024 |
| 注意力头数 $h$ | 12 | 16 |
| 参数量 | 110M | 340M |

架构：**Transformer Encoder**（无 Decoder），使用**双向 Self-Attention**（无因果掩码）。

### 2.2 输入表示

BERT 的输入由三个 embedding 相加：

$$\mathbf{x} = \mathbf{E}_{\text{token}} + \mathbf{E}_{\text{segment}} + \mathbf{E}_{\text{position}}$$

| Embedding | 作用 | 示例 |
|-----------|------|------|
| Token | WordPiece 分词后的 token ID | "playing" → "play" + "##ing" |
| Segment | 区分句子 A 和句子 B | 句子对任务 |
| Position | 可学习的位置编码 | 最大 512 |

**特殊 token**：
- `[CLS]`：序列开头，其最终隐状态用于分类任务
- `[SEP]`：句子分隔符

---

## 三、预训练任务

### 3.1 Masked Language Model (MLM)

**做法**：随机遮盖输入中 15% 的 token，让模型预测被遮盖的词。

**遮盖策略**（对被选中的 15% token）：

| 操作 | 比例 | 目的 |
|------|------|------|
| 替换为 `[MASK]` | 80% | 让模型学习预测 |
| 替换为随机 token | 10% | 增加鲁棒性，防止依赖 `[MASK]` |
| 保持不变 | 10% | 鼓励模型关注所有 token |

**损失函数**：只计算被遮盖位置的交叉熵损失。

$$\mathcal{L}_{\text{MLM}} = -\sum_{i \in \text{masked}} \log P(x_i | \mathbf{x}_{\backslash i})$$

### 3.2 Next Sentence Prediction (NSP)

**做法**：给定句子 A 和 B，判断 B 是否是 A 的下一句。

| 输入 | 标签 |
|------|------|
| "[CLS] 今天天气很好 [SEP] 适合出去玩 [SEP]" | IsNext |
| "[CLS] 今天天气很好 [SEP] 猫是液体 [SEP]" | NotNext |

用 `[CLS]` 的隐状态做二分类。

> 后续研究（RoBERTa）发现 NSP 对性能提升有限，部分后续模型移除了此任务。

### 3.3 双向 vs 单向

| 模型 | 方向 | 上下文 | 适合任务 |
|------|------|--------|----------|
| **GPT** | 左→右 | 只看左侧上下文 | 文本生成 |
| **BERT** | 双向 | 同时看左右上下文 | 理解任务（分类、NER、QA） |

BERT 的双向性使它在理解任务上大幅领先单向模型。代价是无法直接做生成。

---

## 四、微调（Fine-tuning）

微调时在 BERT 之上添加一个简单的任务头，整个模型端到端训练：

### 4.1 分类任务

```
[CLS] token 的输出 → Linear(d, num_classes) → Softmax → 类别
```

### 4.2 序列标注（NER）

```
每个 token 的输出 → Linear(d, num_tags) → Softmax → 逐 token 标签
```

### 4.3 阅读理解（QA）

```
每个 token 的输出 → Linear(d, 2) → 预测答案的起始/结束位置
```

### 4.4 微调超参数

| 参数 | 推荐值 |
|------|--------|
| 学习率 | 2e-5 ~ 5e-5 |
| Batch size | 16 / 32 |
| Epochs | 2 ~ 4 |
| Warmup | 总步数的 10% |

---

## 五、BERT 家族演进

| 模型 | 改进 | 关键创新 |
|------|------|----------|
| **RoBERTa** | 训练策略优化 | 去除 NSP、更大 batch、动态 masking |
| **ALBERT** | 参数效率 | 跨层参数共享、矩阵分解 embedding |
| **DistilBERT** | 知识蒸馏压缩 | 保留 97% 性能，参数减少 40% |
| **DeBERTa** | 注意力改进 | 解耦内容/位置的注意力计算 |
| **ELECTRA** | 预训练效率 | 替换检测（非 MLM），所有 token 参与训练 |

---

## 六、代码示例：使用 HuggingFace 微调 BERT

```python
from transformers import BertTokenizer, BertForSequenceClassification
from transformers import Trainer, TrainingArguments
import torch

# 加载预训练模型和分词器
tokenizer = BertTokenizer.from_pretrained('bert-base-uncased')
model = BertForSequenceClassification.from_pretrained(
    'bert-base-uncased', num_labels=2
)

# 分词
inputs = tokenizer("Hello, BERT is amazing!", return_tensors="pt",
                    padding=True, truncation=True, max_length=128)
print(inputs.keys())  # dict_keys(['input_ids', 'token_type_ids', 'attention_mask'])

# 前向传播
outputs = model(**inputs, labels=torch.tensor([1]))
loss = outputs.loss
logits = outputs.logits
print(f"loss: {loss.item():.4f}, logits shape: {logits.shape}")

# 微调配置
training_args = TrainingArguments(
    output_dir='./results',
    num_train_epochs=3,
    per_device_train_batch_size=16,
    learning_rate=2e-5,
    warmup_ratio=0.1,
    weight_decay=0.01,
)
# trainer = Trainer(model=model, args=training_args, train_dataset=..., ...)
# trainer.train()
```

---

## 七、常见问题

**Q1: BERT 为什么不能直接做文本生成？**

**A**: BERT 使用双向 Self-Attention，位置 $i$ 可以看到位置 $i+1$ 的信息。生成时，未来 token 还不存在，无法提供信息。自回归生成需要因果掩码（GPT 的方式）。

**Q2: MLM 为什么只遮盖 15% 而不是更多？**

**A**: 遮盖比例是效率与信息量的权衡：
- 遮盖太少 → 每个 batch 的训练信号太弱，效率低
- 遮盖太多 → 上下文不足以推断被遮盖词，任务太难
- 15% 是实验得到的较优平衡点

**Q3: WordPiece 分词是什么？**

**A**: 一种子词分词算法，将稀有词拆分为常见的子词单元：
- "unhappiness" → "un" + "##happi" + "##ness"
- 好处：词表大小可控（~30K），OOV（未知词）问题大幅减少

---

## 八、关键要点总结

| 要点 | 内容 |
|------|------|
| 预训练-微调 | 先学通用语言知识，再适配具体任务 |
| BERT 架构 | Transformer Encoder，双向 Self-Attention |
| MLM | 遮盖 15% token 预测，学习双向上下文表示 |
| NSP | 判断句子对是否连续（后续研究认为作用有限） |
| 微调 | 加简单任务头，端到端训练，学习率 2e-5 级别 |
| 局限性 | 无法做生成任务，最大长度受限（512） |

---

## 导航
⬅️ [[03-位置编码]] | ➡️ [[05-GPT系列与自回归生成]] | 🏠 [[../README|主页]]
