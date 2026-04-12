---
tags: [LLM, 论文精读, BERT, 预训练, MLM, Google]
aliases:
  - BERT 论文
  - Devlin et al. 2019
  - Pre-training of Deep Bidirectional Transformers
phase: 3
---

# 论文精读：BERT

> **论文信息**
> - **标题**: BERT: Pre-training of Deep Bidirectional Transformers for Language Understanding
> - **作者**: Devlin, Chang, Lee, Toutanova
> - **机构**: Google AI Language
> - **发表**: NAACL 2019
> - **引用**: 80,000+

> [!info] 🔗 关联笔记
> - [[../3.Transformer/04-BERT与预训练]]
> - [[../3.Transformer/02-Transformer架构全解]]
> - [[Attention-Is-All-You-Need]]

---

## 一、核心贡献

**提出双向预训练语言模型**：通过 MLM（Masked Language Model）实现真正的双向上下文编码，在 11 个 NLP 任务上同时刷新 SOTA。奠定了"预训练-微调"范式。

---

## 二、关键创新

### 2.1 双向编码

| 模型 | 方向 | 局限 |
|------|------|------|
| GPT | 左→右 | 只看到左侧上下文 |
| ELMo | 左→右 + 右→左（独立） | 两个方向没有交互 |
| **BERT** | **真正双向** | 每个 token 同时关注左右全部上下文 |

### 2.2 Masked Language Model (MLM)

- 随机遮盖 15% 的 token
- 80% 替换为 `[MASK]`，10% 随机替换，10% 保持不变
- 预测被遮盖的原始 token

$$\mathcal{L}_{\text{MLM}} = -\sum_{i \in \text{masked}} \log P(x_i | \mathbf{x}_{\backslash i})$$

### 2.3 Next Sentence Prediction (NSP)

- 50% 正例（B 是 A 的下一句），50% 负例（B 是随机句子）
- 用 `[CLS]` 的表示做二分类

> 后续 RoBERTa 证明 NSP 作用有限，可以去除。

---

## 三、模型配置

| 配置 | Base | Large |
|------|------|-------|
| 层数 | 12 | 24 |
| 隐藏维度 | 768 | 1024 |
| 注意力头 | 12 | 16 |
| 参数量 | 110M | 340M |
| 训练数据 | BooksCorpus + English Wikipedia (~16GB) |

---

## 四、微调范式

```
预训练 BERT → 加任务特定头 → 端到端微调
```

| 任务类型 | 使用表示 | 任务头 |
|----------|---------|--------|
| 句子分类 | `[CLS]` | Linear + Softmax |
| 序列标注 | 每个 token | Linear + Softmax (per token) |
| 问答 | 每个 token | 预测 start/end 位置 |
| 句子对任务 | `[CLS]` + Segment Embedding | Linear + Softmax |

---

## 五、实验结果

| 基准 | BERT-Large | 之前 SOTA | 提升 |
|------|-----------|-----------|------|
| GLUE | 80.5 | 72.8 | +7.7 |
| SQuAD 1.1 (F1) | 93.2 | 91.7 | +1.5 |
| SQuAD 2.0 (F1) | 83.1 | 66.3 | +16.8 |

---

## 六、历史意义

| 维度 | 影响 |
|------|------|
| **范式转换** | 从"特征工程"到"预训练-微调"，NLP 研究范式彻底改变 |
| **通用表示** | 一个模型适配多种任务，不再需要为每个任务设计专门架构 |
| **NLP 的 ImageNet 时刻** | 类比 CV 中 ImageNet 预训练对下游任务的推动 |
| **后续家族** | RoBERTa, ALBERT, DeBERTa, ELECTRA 等改进模型 |

---

## 七、局限性

| 局限 | 说明 |
|------|------|
| 无法做生成 | 双向注意力不兼容自回归生成 |
| 预训练/微调不匹配 | 预训练有 `[MASK]`，微调没有 |
| 最大长度限制 | 512 tokens |
| NSP 效果有限 | RoBERTa 证明去除 NSP 效果更好 |

---

## 八、训练细节与消融实验

### 训练配置

| 配置 | BERT-Base | BERT-Large |
|------|-----------|------------|
| 层数 / 头数 / 隐藏维度 | 12 / 12 / 768 | 24 / 16 / 1024 |
| 参数量 | 110M | 340M |
| 训练数据 | BooksCorpus + Wikipedia（3.3B tokens） |
| Batch Size | 256 序列 × 512 tokens |
| 训练步数 | 1M 步（~40 epochs） |
| 优化器 | Adam（lr = 1e-4, warmup 10K 步, 线性衰减） |

### 消融实验关键发现

- **去掉 NSP**：MLM 单独训练效果接近完整 BERT（RoBERTa 后续证实 NSP 可去掉）
- **MLM 比率**：15% mask 率是平衡训练效率和效果的最优点
- **模型大小**：所有任务上，BERT-Large 一致优于 BERT-Base，验证 scaling 有效
- **微调 vs 特征提取**：微调全部参数效果 > 只提取特征用分类器

---

## 九、面试高频考点

**Q1: BERT 的 MLM 是怎么做的？为什么不是 100% mask？**

**A**: 随机选择 15% token，其中 80% 替换为 `[MASK]`，10% 替换为随机 token，10% 保持不变。不 100% mask 是因为微调时没有 `[MASK]`，需要让模型也学会处理正常 token（减少预训练/微调不匹配）。

**Q2: BERT 和 GPT 的核心区别？**

**A**: BERT 是双向 Encoder（MLM），看到完整上下文，擅长理解任务（分类、NER、QA）。GPT 是单向 Decoder（自回归），只看左侧上下文，擅长生成任务。BERT 不能做文本生成，GPT 不能做高效的双向编码。

**Q3: 为什么 RoBERTa 去掉了 NSP？**

**A**: RoBERTa 实验发现 NSP 对下游任务帮助不大甚至有害，原因是 NSP 的负样本（不同文档的句子）太容易区分，模型可能通过 topic 而非逻辑关系来判断。去掉 NSP 后性能反而提升。

---

## 导航
⬅️ [[Attention-Is-All-You-Need]] | ➡️ [[GPT-series]] | 🏠 [[../README|主页]]
