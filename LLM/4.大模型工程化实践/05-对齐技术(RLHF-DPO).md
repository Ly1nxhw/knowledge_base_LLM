---
tags: [LLM, RLHF, DPO, 对齐, 人类反馈, PPO, 安全]
aliases:
  - 对齐技术
  - RLHF
  - DPO
  - 人类反馈强化学习
  - Constitutional AI
phase: 4
---

# 05 - 对齐技术（RLHF / DPO）

> **学习目标**：理解 LLM 对齐的必要性，掌握 RLHF 三阶段训练流程（SFT → RM → PPO）的原理，了解 DPO 如何简化对齐流程，认识 Constitutional AI 等替代方案。

> [!info] 🔗 关联知识
> - SFT 微调 $\to$ [[03-Fine-tuning(LoRA-QLoRA)]]
> - GPT 系列对齐演进 $\to$ [[../3.Transformer/05-GPT系列与自回归生成]]
> - Prompt Engineering 与对齐的关系 $\to$ [[01-Prompt-Engineering]]
> - 强化学习基础（PPO）$\to$ 外部资源

---

## 一、为什么需要对齐

### 1.1 预训练模型的问题

预训练目标是"预测下一个 token"，这与"成为有用、安全的助手"之间存在鸿沟：

| 问题 | 示例 |
|------|------|
| **不遵循指令** | 用户问问题，模型继续补全文本而非回答 |
| **有害内容** | 训练数据中有毒内容，模型可能输出偏见/暴力内容 |
| **幻觉** | 模型自信地编造不存在的事实 |
| **冗长/废话** | 输出大量无关内容 |

### 1.2 对齐目标（3H 原则）

| 原则 | 含义 |
|------|------|
| **Helpful（有用）** | 准确、完整地回答用户的问题 |
| **Honest（诚实）** | 不编造事实，不确定时承认不知道 |
| **Harmless（无害）** | 拒绝有害请求，不输出危险信息 |

---

## 二、RLHF 三阶段流程

### 2.1 整体架构

```
阶段 1: SFT（监督微调）
预训练模型 + 高质量对话数据 → SFT 模型

阶段 2: RM（奖励模型训练）
SFT 模型生成多个回答 + 人类标注偏好排序 → 奖励模型

阶段 3: PPO（强化学习优化）
SFT 模型 + 奖励模型 → PPO 训练 → 对齐后的模型
```

### 2.2 阶段 1：SFT（Supervised Fine-Tuning）

在高质量的人工编写对话数据上微调预训练模型：

| 要素 | 说明 |
|------|------|
| 数据来源 | 人工标注员编写示范对话 |
| 数据量 | 通常 10K-100K 条 |
| 训练方式 | 标准交叉熵损失，与普通微调相同 |
| 目的 | 让模型学会"对话"格式和基本的指令遵循 |

### 2.3 阶段 2：奖励模型（Reward Model）

**核心思想**：训练一个模型来模拟人类的偏好判断。

**数据收集**：
1. 给定 prompt，用 SFT 模型生成 $k$ 个不同回答
2. 人类标注员对回答进行排序：$y_1 \succ y_2 \succ \cdots \succ y_k$

**训练目标**（Bradley-Terry 模型）：

$$\mathcal{L}_{\text{RM}} = -\mathbb{E}_{(y_w, y_l)} \left[ \log \sigma(r_\theta(x, y_w) - r_\theta(x, y_l)) \right]$$

- $r_\theta(x, y)$：奖励模型对 prompt $x$ 和回答 $y$ 的打分
- $y_w$：被偏好的回答（winner）
- $y_l$：被拒绝的回答（loser）
- $\sigma$：Sigmoid 函数

**实现**：通常在 SFT 模型基础上，将输出层替换为标量值头。

### 2.4 阶段 3：PPO 优化

使用强化学习（PPO 算法）优化策略模型，使其生成的回答获得更高的奖励分数。

**目标函数**：

$$\max_{\pi_\theta} \mathbb{E}_{x \sim D, y \sim \pi_\theta(y|x)} \left[ r_\phi(x, y) \right] - \beta \cdot D_{\text{KL}}\left[\pi_\theta(y|x) \| \pi_{\text{ref}}(y|x)\right]$$

| 项 | 含义 |
|----|------|
| $r_\phi(x, y)$ | 奖励模型的分数（越高越好） |
| $D_{\text{KL}}[\pi_\theta \| \pi_{\text{ref}}]$ | 与 SFT 模型的 KL 散度惩罚 |
| $\beta$ | KL 惩罚系数 |

**KL 惩罚的作用**：防止模型为了追求高奖励而过度偏离原始能力（reward hacking）。

### 2.5 RLHF 的挑战

| 挑战 | 说明 |
|------|------|
| **训练不稳定** | PPO 超参数敏感，训练容易发散 |
| **Reward Hacking** | 模型找到奖励模型的漏洞，得高分但回答质量差 |
| **成本高** | 需要训练和部署 4 个模型（SFT + RM + Policy + Reference） |
| **标注质量** | 人类偏好具有主观性和不一致性 |

---

## 三、DPO：直接偏好优化

### 3.1 核心思想

DPO 的关键洞察：**奖励模型可以用策略模型隐式表达**，无需显式训练 RM 和运行 PPO。

数学上，RLHF 的最优策略满足：

$$r(x, y) = \beta \log \frac{\pi^*(y|x)}{\pi_{\text{ref}}(y|x)} + \beta \log Z(x)$$

将此代入 Bradley-Terry 模型，得到 DPO 损失：

$$\mathcal{L}_{\text{DPO}} = -\mathbb{E}_{(x, y_w, y_l)} \left[ \log \sigma \left( \beta \log \frac{\pi_\theta(y_w|x)}{\pi_{\text{ref}}(y_w|x)} - \beta \log \frac{\pi_\theta(y_l|x)}{\pi_{\text{ref}}(y_l|x)} \right) \right]$$

### 3.2 DPO vs RLHF

| 维度 | RLHF (PPO) | DPO |
|------|------------|-----|
| **需要奖励模型** | ✅ 单独训练 | ❌ 不需要 |
| **强化学习** | ✅ PPO 算法 | ❌ 纯监督学习 |
| **训练稳定性** | 不稳定，超参敏感 | 稳定，类似 SFT |
| **显存需求** | 4 个模型同时在线 | 2 个模型（policy + reference） |
| **实现复杂度** | 高 | 低（几行代码） |
| **效果** | 理论最优（但实践中调参困难） | 效果相当，某些场景更优 |

### 3.3 DPO 数据格式

```json
{
  "prompt": "解释量子力学的基本原理",
  "chosen": "量子力学是描述微观粒子行为的物理理论...(详细、准确的回答)",
  "rejected": "量子力学就是说猫可以又死又活...(过于简化、不准确的回答)"
}
```

---

## 四、其他对齐方法

### 4.1 Constitutional AI (CAI)

Anthropic 提出的方法，用 AI 自身来进行对齐：

```
1. 生成回答
2. AI 依据预定义的"宪法"（安全准则）评判回答
3. AI 自我修正
4. 用修正后的偏好数据训练
```

**优势**：减少对人类标注的依赖，可扩展性更好。

### 4.2 RLAIF（AI 反馈强化学习）

用强大的 AI 模型代替人类标注偏好数据：
- 成本更低
- 一致性更好
- 可能缺乏人类的微妙判断

### 4.3 KTO（Kahneman-Tversky Optimization）

不需要成对偏好数据，只需要单条回答标注"好"或"坏"：

$$\mathcal{L}_{\text{KTO}} = \lambda_w \sigma(-r_w) + \lambda_l \sigma(r_l)$$

更容易收集数据，但理论保证弱于 DPO。

### 4.4 方法对比

| 方法 | 数据需求 | 训练复杂度 | 效果 |
|------|----------|-----------|------|
| RLHF (PPO) | 成对偏好 + RM | 高 | 强 |
| DPO | 成对偏好 | 低 | 强 |
| KTO | 单条好/坏标注 | 低 | 中 |
| CAI | 少量人工 + AI | 中 | 强 |

---

## 五、对齐训练的完整流程

```
预训练基座模型（如 LLaMA-2-70B）
        ↓
阶段 1: SFT
  数据: 高质量指令-回答对 (~100K)
  结果: 能对话但对齐不够的模型
        ↓
阶段 2: 偏好对齐（DPO 或 RLHF）
  数据: 偏好对比数据 (~50K pairs)
  结果: 对齐后的 Chat 模型
        ↓
阶段 3: 安全对齐（可选）
  数据: 红队测试 + 安全偏好数据
  结果: 拒绝有害请求的安全模型
```

---

## 六、代码示例：DPO 训练

```python
from transformers import AutoModelForCausalLM, AutoTokenizer
from trl import DPOTrainer, DPOConfig

# 加载模型
model = AutoModelForCausalLM.from_pretrained("your-sft-model")
ref_model = AutoModelForCausalLM.from_pretrained("your-sft-model")
tokenizer = AutoTokenizer.from_pretrained("your-sft-model")

# DPO 数据格式
# dataset 包含 "prompt", "chosen", "rejected" 三列

# 训练配置
training_args = DPOConfig(
    output_dir="./dpo-output",
    num_train_epochs=1,
    per_device_train_batch_size=4,
    gradient_accumulation_steps=4,
    learning_rate=5e-7,         # DPO 学习率通常很小
    beta=0.1,                   # KL 惩罚系数
    warmup_ratio=0.1,
    bf16=True,
    logging_steps=10,
)

# 创建 DPO Trainer
trainer = DPOTrainer(
    model=model,
    ref_model=ref_model,
    args=training_args,
    train_dataset=train_dataset,
    tokenizer=tokenizer,
)

# trainer.train()
```

---

## 七、常见问题

**Q1: SFT 和 RLHF/DPO 的区别是什么？都是微调，为什么还要对齐？**

**A**: SFT 让模型学会"对话格式"和遵循指令，但它只学到了**模仿**——输出看起来像好回答，但不一定真的好。对齐训练教模型区分"好回答 vs 差回答"，学会偏好判断，这是 SFT 做不到的。类比：SFT 是学会说话，RLHF/DPO 是学会说好话。

**Q2: DPO 的 $\beta$ 怎么调？**

**A**:
- $\beta$ 大 → 更接近 SFT 模型（保守）
- $\beta$ 小 → 更积极地优化偏好（但可能过拟合偏好数据）
- 通常 $\beta \in [0.05, 0.5]$，默认 0.1 是不错的起点

**Q3: 偏好数据如何收集？**

**A**: 常见方式：
1. **人工标注**：专业标注员对比回答质量（成本最高，质量最好）
2. **AI 标注**：用 GPT-4 等强模型标注（成本低，质量次之）
3. **用户反馈**：从线上产品的点赞/点踩收集（最真实，但噪声大）

---

## 八、关键要点总结

| 要点 | 内容 |
|------|------|
| 对齐目标 | Helpful + Honest + Harmless (3H) |
| RLHF 流程 | SFT → 奖励模型 → PPO 强化学习 |
| 奖励模型 | 学习人类偏好排序，Bradley-Terry 损失 |
| KL 惩罚 | 防止 reward hacking，保持基础能力 |
| DPO | 去掉 RM 和 PPO，直接从偏好数据优化策略 |
| 实践选择 | DPO 是当前最常用的方案（简单、稳定、效果好） |

---

## 导航
⬅️ [[04-Agent与工具调用]] | ➡️ [[06-推理优化与部署]] | 🏠 [[../README|主页]]
