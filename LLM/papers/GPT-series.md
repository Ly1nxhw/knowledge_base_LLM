---
tags: [LLM, 论文精读, GPT, OpenAI, 自回归, 语言模型]
aliases:
  - GPT 系列论文
  - GPT-1
  - GPT-2
  - GPT-3
  - Language Models are Few-Shot Learners
phase: 3
---

# 论文精读：GPT 系列

> **论文列表**
> - **GPT-1** (2018): Improving Language Understanding by Generative Pre-Training
> - **GPT-2** (2019): Language Models are Unsupervised Multitask Learners
> - **GPT-3** (2020): Language Models are Few-Shot Learners
> - **InstructGPT** (2022): Training language models to follow instructions with human feedback

> [!info] 🔗 关联笔记
> - [[../3.Transformer/05-GPT系列与自回归生成]]
> - [[../3.Transformer/06-Scaling-Laws]]
> - [[../4.大模型工程化实践/05-对齐技术(RLHF-DPO)]]

---

## 一、GPT-1：生成式预训练

### 核心贡献
证明 **Decoder-only Transformer + 自回归预训练 + 微调** 可以在多个 NLP 任务上取得优秀表现。

| 属性 | 值 |
|------|-----|
| 参数量 | 117M（12 层） |
| 训练数据 | BooksCorpus (~5GB) |
| 预训练目标 | 下一个 token 预测 |
| 微调 | 每个任务加线性头 |

### 与 BERT 的时间线
GPT-1 (2018.06) → BERT (2018.10) → GPT-2 (2019.02)

BERT 用双向注意力在理解任务上超越 GPT-1，但 GPT 系列后续证明了单向生成路线的更大潜力。

---

## 二、GPT-2：零样本学习

### 核心论点
**"语言模型就是无监督多任务学习器"**——足够大的语言模型不需要微调，直接用自然语言描述任务即可。

| 属性 | 值 |
|------|-----|
| 参数量 | 1.5B（48 层） |
| 训练数据 | WebText (~40GB，Reddit 高赞链接） |
| 最大长度 | 1024 |
| 创新 | Zero-shot 任务完成 |

### 关键发现
- 模型规模增大后，零样本性能持续提升且未饱和
- 引入 Pre-Norm（LayerNorm 放在 Attention/FFN 之前）

---

## 三、GPT-3：In-Context Learning

### 核心贡献
**发现 In-Context Learning**：大模型可以通过 prompt 中的几个示例"学会"新任务，无需任何参数更新。

| 属性 | 值 |
|------|-----|
| 参数量 | 175B（96 层，$d = 12288$） |
| 训练数据 | ~570GB（过滤后），~300B tokens |
| 训练成本 | ~$4.6M（V100 GPU） |
| Context 长度 | 2048 |

### ICL 的三种模式

| 模式 | Prompt 中的示例数 | 效果 |
|------|-------------------|------|
| Zero-shot | 0 | 依赖任务描述 |
| One-shot | 1 | 明显提升 |
| Few-shot | 2-100 | 最佳，接近微调 |

### 关键发现

| 发现 | 意义 |
|------|------|
| ICL 随规模涌现 | 小模型无此能力，175B 级别才稳定 |
| 无需梯度更新 | 推翻了"必须微调"的范式 |
| 广泛任务覆盖 | 翻译、QA、算术、代码…一个模型搞定 |

---

## 四、InstructGPT：RLHF 对齐

### 核心贡献
**用 RLHF 将 GPT-3 对齐为有用、安全的助手**。1.3B 的 InstructGPT 在人类评估中优于 175B 的 GPT-3。

### 三阶段流程

```
GPT-3 → SFT (13K 条标注数据)
      → 奖励模型 (33K 条偏好排序)
      → PPO 优化 (31K 条 prompt)
      → InstructGPT
```

### 关键发现

| 发现 | 说明 |
|------|------|
| **对齐税** | RLHF 轻微降低某些 NLP 基准分数，但大幅提升实际使用体验 |
| **小模型可胜大模型** | 1.3B InstructGPT > 175B GPT-3（人类评估） |
| **泛化性** | 对训练时未见的指令类型也有良好表现 |

---

## 五、GPT 系列演进总结

| 模型 | 年份 | 参数量 | 核心突破 |
|------|------|--------|----------|
| GPT-1 | 2018 | 117M | 生成式预训练 + 微调 |
| GPT-2 | 2019 | 1.5B | Zero-shot，规模即能力 |
| GPT-3 | 2020 | 175B | In-Context Learning |
| InstructGPT | 2022 | 1.3B-175B | RLHF 对齐 |
| GPT-4 | 2023 | 未公开 | 多模态 + 强推理 |

### 演进逻辑

```
更大的模型 → 涌现新能力（Zero-shot → ICL → 推理）
更好的对齐 → 更安全、更有用的助手
规模 + 对齐 = 实用的 AI 系统
```

---

## 六、对后续工作的影响

| 影响 | 说明 |
|------|------|
| **Decoder-only 成为主流** | LLaMA, Claude, Gemini 均采用此架构 |
| **Scaling Laws** | GPT-3 验证了规模定律的实际效果 |
| **RLHF 标准化** | InstructGPT 的流程成为对齐训练的标准范式 |
| **商业化** | ChatGPT（GPT-3.5）开启 AI 消费级应用时代 |
| **开源运动** | 激发 LLaMA, Mistral 等开源模型的发展 |

---

## 七、训练细节对比

| 配置 | GPT-1 | GPT-2 | GPT-3 |
|------|-------|-------|-------|
| 参数 | 117M | 1.5B | 175B |
| 层/头/维度 | 12/12/768 | 48/—/1600 | 96/96/12288 |
| 上下文长度 | 512 | 1024 | 2048 |
| 训练数据 | BooksCorpus(5GB) | WebText(40GB) | CommonCrawl 等(570GB, 300B tokens) |
| Batch Size | 64 | 512 | 3.2M tokens |
| 训练成本 | — | — | ~$4.6M (估算) |

### GPT-3 Scaling Laws 观察

- PPL（困惑度）随参数量、数据量、计算量呈幂律下降
- 小模型增加数据收益递减，大模型更"数据高效"
- 计算预算固定时，模型更大 + 更少步数 > 模型更小 + 更多步数

---

## 八、面试高频考点

**Q1: GPT 系列是怎么从"文本生成器"变成"通用助手"的？**

**A**: GPT-1（预训练+微调）→ GPT-2（zero-shot，证明规模带来能力）→ GPT-3（few-shot ICL，无需微调）→ InstructGPT（RLHF 对齐，让模型听从指令）。核心：规模 + 对齐。

**Q2: In-Context Learning 是什么？为什么有效？**

**A**: 在 prompt 中给出 k 个示例，模型直接在推理时"学习"并完成任务，无需梯度更新。可能的解释：大模型预训练时已隐式学会了"根据上下文模式做推断"的元能力。ICL 在 175B 级别涌现，小模型不具备。

**Q3: RLHF 三阶段是什么？**

**A**: ① SFT（Supervised Fine-Tuning）：用人工标注的高质量对话微调 ② RM（Reward Model）：用人类偏好排序训练奖励模型 ③ PPO：用奖励模型的信号通过强化学习优化策略模型。关键发现：1.3B InstructGPT > 175B GPT-3（人类评估）。

**Q4: Decoder-only 为什么成为 LLM 主流架构？**

**A**: ① 自回归生成天然适配文本生成 ② 训练目标简单统一（下一个 token 预测）③ Scaling Laws 在 Decoder-only 上验证最充分 ④ 无需任务特定的头部设计，ICL 通用性强。

---

## 导航
⬅️ [[BERT]] | ➡️ [[LoRA]] | 🏠 [[../README|主页]]
