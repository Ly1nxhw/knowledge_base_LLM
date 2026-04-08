---
tags: [LLM, Fine-tuning, LoRA, QLoRA, PEFT, 参数高效微调]
aliases:
  - Fine-tuning
  - LoRA
  - QLoRA
  - 参数高效微调
  - PEFT
phase: 4
---

# 03 - Fine-tuning（LoRA / QLoRA）

> **学习目标**：理解全量微调与参数高效微调（PEFT）的区别，掌握 LoRA 的低秩分解原理和 QLoRA 的量化微调方案，了解微调数据准备和实践流程。

> [!info] 🔗 关联知识
> - 预训练-微调范式 $\to$ [[../3.Transformer/04-BERT与预训练]]
> - RAG 与 Fine-tuning 的选择 $\to$ [[02-RAG检索增强生成]]
> - 对齐训练（SFT 阶段）$\to$ [[05-对齐技术(RLHF-DPO)]]
> - 推理优化中的量化 $\to$ [[06-推理优化与部署]]

---

## 一、为什么要微调

### 1.1 预训练模型的不足

预训练模型有通用语言能力，但缺乏：
- **特定领域知识**（如医疗、法律术语）
- **特定输出格式**（如结构化 JSON 输出）
- **特定行为风格**（如客服话术、代码风格）
- **指令遵循能力**（基座模型 vs Chat 模型）

### 1.2 微调的类型

| 类型 | 目的 | 数据规模 |
|------|------|----------|
| **SFT（监督微调）** | 学会遵循指令、生成高质量回答 | 1K-100K 条 |
| **领域适配** | 注入领域知识和术语 | 10K-1M 条 |
| **风格调整** | 调整输出格式、语气、长度 | 数百条即可 |

---

## 二、全量微调 vs 参数高效微调

### 2.1 全量微调 (Full Fine-tuning)

更新模型的**所有参数**：

$$\theta' = \theta - \alpha \nabla_\theta \mathcal{L}(\theta)$$

| 优点 | 缺点 |
|------|------|
| 理论最优效果 | 7B 模型需 ~56GB 显存（fp16 参数 + Adam 状态） |
| 灵活性最高 | 存储成本高：每个任务保存完整模型副本 |

### 2.2 参数高效微调 (PEFT)

只训练**少量新增参数**，冻结原始模型权重。

| 方法 | 可训练参数占比 | 核心思想 |
|------|---------------|----------|
| **LoRA** | ~0.1-1% | 低秩矩阵分解近似权重更新 |
| **QLoRA** | ~0.1-1% | 量化基座模型 + LoRA |
| **Prefix Tuning** | ~0.1% | 在每层添加可训练的前缀向量 |
| **Adapter** | ~1-3% | 在 Transformer 层间插入小网络 |

---

## 三、LoRA：低秩适配

### 3.1 核心思想

预训练权重 $W_0 \in \mathbb{R}^{d \times k}$ 在微调时的更新量 $\Delta W$ 是**低秩的**。

$$W = W_0 + \Delta W = W_0 + BA$$

其中：
- $B \in \mathbb{R}^{d \times r}$，$A \in \mathbb{R}^{r \times k}$
- $r \ll \min(d, k)$（秩远小于原始维度）

### 3.2 数学原理

原始前向传播：$h = W_0 x$

LoRA 前向传播：$h = W_0 x + BAx = W_0 x + \frac{\alpha}{r} BAx$

| 参数 | 含义 |
|------|------|
| $r$ | LoRA 秩，通常 4-64 |
| $\alpha$ | 缩放因子，控制 LoRA 更新的幅度 |
| $\alpha / r$ | 有效缩放比，通常 $\alpha = 2r$ |

### 3.3 参数量对比

以 7B 模型的单个 attention 投影矩阵 $(4096 \times 4096)$ 为例：

| 方式 | 参数量 | 占比 |
|------|--------|------|
| 全量微调 | $4096^2 = 16.8M$ | 100% |
| LoRA ($r=8$) | $4096 \times 8 \times 2 = 65.5K$ | 0.39% |
| LoRA ($r=64$) | $4096 \times 64 \times 2 = 524K$ | 3.1% |

### 3.4 初始化

- $A$：Kaiming 正态分布初始化
- $B$：**零初始化**

这保证训练开始时 $BA = 0$，LoRA 不改变原始模型的行为。

### 3.5 应用位置

通常对 Transformer 中的以下矩阵添加 LoRA：

| 矩阵 | 维度 |
|------|------|
| $W_q, W_k, W_v, W_o$ | Attention 投影矩阵 |
| $W_{\text{up}}, W_{\text{down}}, W_{\text{gate}}$ | FFN/MLP 矩阵 |

实践中至少对 $W_q, W_v$ 添加 LoRA，更多矩阵效果更好但成本更高。

---

## 四、QLoRA：量化 + LoRA

### 4.1 动机

7B 模型全精度 (fp32) 需要 ~28GB 显存，fp16 需要 ~14GB。即使用 LoRA，基座模型仍需加载到 GPU。

QLoRA 的方案：**将基座模型量化到 4-bit，只在量化模型上训练 LoRA 适配器**。

### 4.2 关键技术

| 技术 | 说明 |
|------|------|
| **4-bit NormalFloat (NF4)** | 信息论最优的 4-bit 数据类型，适合正态分布的权重 |
| **双重量化** | 对量化常数再次量化，进一步节省显存 |
| **分页优化器** | 在 GPU 显存不足时，将优化器状态转移到 CPU |

### 4.3 显存对比

以 LLaMA-7B 为例：

| 方案 | 显存 | 可用 GPU |
|------|------|----------|
| 全量微调 fp16 | ~56GB | A100 80GB |
| LoRA fp16 | ~16GB | RTX 4090 |
| QLoRA 4-bit | ~6GB | RTX 3060 12GB |

QLoRA 让**消费级 GPU 也能微调大模型**。

---

## 五、微调数据准备

### 5.1 数据格式

**Instruction 格式**（最常用）：

```json
{
  "instruction": "将以下英文翻译为中文",
  "input": "The weather is nice today.",
  "output": "今天天气很好。"
}
```

**对话格式**：

```json
{
  "conversations": [
    {"role": "user", "content": "解释什么是 RAG"},
    {"role": "assistant", "content": "RAG（检索增强生成）是..."}
  ]
}
```

### 5.2 数据质量要点

| 原则 | 说明 |
|------|------|
| **质量 > 数量** | 1000 条高质量数据 > 100K 条低质量数据 |
| **多样性** | 覆盖不同任务类型、输入长度、难度级别 |
| **格式一致** | 输出格式要统一（全用 Markdown 或全用纯文本） |
| **去除噪声** | 删除矛盾、错误、重复的样本 |

---

## 六、实践代码

```python
from transformers import AutoModelForCausalLM, AutoTokenizer, BitsAndBytesConfig
from peft import LoraConfig, get_peft_model, prepare_model_for_kbit_training
import torch

# ===== 1. 加载量化模型（QLoRA）=====
bnb_config = BitsAndBytesConfig(
    load_in_4bit=True,
    bnb_4bit_quant_type="nf4",
    bnb_4bit_compute_dtype=torch.bfloat16,
    bnb_4bit_use_double_quant=True,
)

model = AutoModelForCausalLM.from_pretrained(
    "meta-llama/Llama-2-7b-hf",
    quantization_config=bnb_config,
    device_map="auto",
)
tokenizer = AutoTokenizer.from_pretrained("meta-llama/Llama-2-7b-hf")

# ===== 2. 配置 LoRA =====
model = prepare_model_for_kbit_training(model)

lora_config = LoraConfig(
    r=16,                          # LoRA 秩
    lora_alpha=32,                 # 缩放因子
    target_modules=["q_proj", "v_proj", "k_proj", "o_proj",
                    "gate_proj", "up_proj", "down_proj"],
    lora_dropout=0.05,
    bias="none",
    task_type="CAUSAL_LM"
)

model = get_peft_model(model, lora_config)
model.print_trainable_parameters()
# trainable params: 39,976,960 || all params: 6,778,990,592 || trainable%: 0.59%

# ===== 3. 训练（使用 transformers Trainer）=====
from transformers import TrainingArguments, Trainer

training_args = TrainingArguments(
    output_dir="./lora-output",
    num_train_epochs=3,
    per_device_train_batch_size=4,
    gradient_accumulation_steps=4,  # 有效 batch_size = 16
    learning_rate=2e-4,
    warmup_ratio=0.03,
    lr_scheduler_type="cosine",
    bf16=True,
    logging_steps=10,
    save_strategy="epoch",
)

# trainer = Trainer(model=model, args=training_args, train_dataset=..., ...)
# trainer.train()

# ===== 4. 合并权重 =====
# merged_model = model.merge_and_unload()  # LoRA 合并回基座
# merged_model.save_pretrained("./merged-model")
```

---

## 七、常见问题

**Q1: LoRA 的秩 $r$ 如何选择？**

**A**: 
- **通用规则**：$r = 8 \sim 64$，越大越接近全量微调
- **简单任务**（格式调整、风格）：$r = 4 \sim 8$
- **复杂任务**（领域知识注入）：$r = 32 \sim 64$
- 通常 $r = 16$ 是不错的默认值

**Q2: LoRA 微调后的模型怎么部署？**

**A**: 两种方式：
1. **合并部署**：`merge_and_unload()` 将 LoRA 权重合并回基座，得到完整模型
2. **分离部署**：基座模型 + LoRA 适配器文件（几十 MB），运行时动态加载。支持一个基座模型服务多个 LoRA（如 vLLM 的 Multi-LoRA）

**Q3: QLoRA 的效果会比全量微调差很多吗？**

**A**: 在大多数任务上差距很小（<1%）。QLoRA 论文证明 4-bit 量化 + LoRA 可以匹配 16-bit 全量微调的性能。关键是数据质量而非训练精度。

---

## 八、关键要点总结

| 要点 | 内容 |
|------|------|
| LoRA 原理 | $\Delta W = BA$，低秩分解近似权重更新 |
| 参数效率 | 只训练 ~0.1-1% 参数，效果接近全量微调 |
| QLoRA | 4-bit 量化基座 + LoRA，6GB 显存微调 7B 模型 |
| 数据准备 | 质量 > 数量，格式一致，覆盖多样性 |
| $r$ 选择 | 默认 16，简单任务 8，复杂任务 32-64 |

---

## 导航
⬅️ [[02-RAG检索增强生成]] | ➡️ [[04-Agent与工具调用]] | 🏠 [[../README|主页]]
