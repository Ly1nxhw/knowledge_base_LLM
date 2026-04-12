---
tags: [LLM, Tokenizer, BPE, SentencePiece, 文本预处理]
aliases:
  - Tokenizer
  - BPE
  - 分词器
  - 词表构建
phase: 3
---

# 01 - Tokenizer 与 BPE

> **学习目标**：理解 LLM 如何将文本转换为数字。掌握 BPE 算法原理、Tokenizer 的设计权衡，以及实际使用中的常见问题。

> [!info] 🔗 关联知识
> - Transformer 架构 $\to$ [[02-Transformer架构全解]]
> - Embedding 层 $\to$ [[03-Embedding与位置编码]]

---

## 一、为什么需要 Tokenizer

原始文本是字符序列，神经网络需要数字输入。Tokenizer 负责：

1. **分词**：将文本拆成 token（子词/词/字符）
2. **编码**：token $\to$ token ID（整数索引）
3. **解码**：token ID $\to$ 可阅读文本

```python
# GPT-2 Tokenizer 示例
text = "Hello, world!"
tokens = ["Hello", ",", " world", "!"]  # 分词结果
token_ids = [15496, 11, 995, 0]        # 编码结果
```

---

## 二、主流分词方法对比

| 方法 | 粒度 | 优点 | 缺点 | 代表 |
|------|------|------|------|------|
| **字符级** | 单字 | 词表极小、无 OOV | 序列超长、无语义 | 早期 RNN |
| **词级** | 整词 | 语义完整 | 词表巨大、大量 OOV | Word2Vec |
| **子词级** | 子词片段 | 平衡词表大小和 OOV | 需要学习算法 | **BPE, WordPiece, Unigram** |

**OOV（Out-Of-Vocabulary）**：词表中没有的词，词级分词必须处理（如拆成字符或 `<UNK>`）。

---

## 三、BPE（Byte Pair Encoding）算法

### 3.1 核心思想

从字符开始，**迭代合并出现频率最高的字符对**，直到达到目标词表大小。

```
初始语料：["low", "lower", "newest", "widest"]
拆成字符：l o w </w>, l o w e r </w>, n e w e s t </w>, w i d e s t </w>

第1轮：'e' + 's' 出现2次 → 合并为 'es'
第2轮：'es' + 't' 出现2次 → 合并为 'est'  
第3轮：'l' + 'ow' 出现2次 → 合并为 'low'
...
最终词表包含：low, lower, newest, widest, est, ow, er...
```

### 3.2 训练流程

```python
def train_bpe(corpus, vocab_size):
    # 1. 拆成字符
    vocab = set(char for word in corpus for char in word)
    word_freq = Counter((tuple(word) + ('</w>',)) for word in corpus)
    
    # 2. 迭代合并
    while len(vocab) < vocab_size:
        # 统计相邻符号对频率
        pairs = get_stats(word_freq)
        best = max(pairs, key=pairs.get)
        
        # 合并频率最高的对
        word_freq = merge_vocab(best, word_freq)
        vocab.add(''.join(best))
    
    return vocab
```

### 3.3 编码（推理时）

遇到新词，**贪心最长匹配**：

```
新词："lowest"
词表中有：low, lower, est, er, e, s, t...

最长匹配：low + est → 编码为 ["low", "est"]
如果词表无匹配，拆成字符或 <UNK>
```

---

## 四、实际 Tokenizer 对比

| Tokenizer | 训练数据 | 词表大小 | 特点 | 代表模型 |
|-----------|---------|---------|------|---------|
| **GPT-2** | WebText | 50,257 | BPE，合并 `<|endoftext|>` | GPT-2/3 |
| **SentencePiece** | 多语言 | 32,000-256,000 | BPE/Unigram，独立空格处理 | T5, LLaMA |
| **WordPiece** | 多语言 | 32,768 | Google 提出，BERT 使用 | BERT |
| **tiktoken** | 多语言 | 100,256 | GPT-4，快速 Rust 实现 | GPT-4 |

**SentencePiece 优势**：
- 空格视为独立 token（`▁`），区分 "hello world" 和 "helloworld"
- 不依赖语言预处理（中文不需要先分词）
- 支持 BPE 和 Unigram 两种算法

---

## 五、Python 实践

### 使用 tiktoken（GPT-2/3/4 词表）

```python
import tiktoken

# 加载 GPT-4 编码器
enc = tiktoken.encoding_for_model("gpt-4")

# 编码
text = "Hello, 世界!"
tokens = enc.encode(text)           # [9906, 11, 39325, 243, 0]
print(f"Token IDs: {tokens}")
print(f"Token 数: {len(tokens)}, 字符数: {len(text)}")

# 解码
decoded = enc.decode(tokens)        # "Hello, 世界!"

# 查看具体 token
for tid in tokens:
    print(f"{tid}: {enc.decode([tid])!r}")
```

### 使用 transformers AutoTokenizer

```python
from transformers import AutoTokenizer

# 加载 LLaMA Tokenizer
tokenizer = AutoTokenizer.from_pretrained("meta-llama/Llama-2-7b")

text = "这是一个测试。"
tokens = tokenizer.encode(text)
print(f"Tokens: {tokens}")
print(f"Token 数: {len(tokens)}")

# 添加特殊 token
prompt = tokenizer.apply_chat_template(
    [{"role": "user", "content": "你好"}],
    tokenize=False
)
```

---

## 六、设计权衡与陷阱

### 词表大小选择

| 词表大小 | 序列长度 | 词表层参数量 | 适用场景 |
|---------|---------|-------------|---------|
| 32K | 较长 | 小 | 资源受限、通用模型 |
| 50K-100K | 中等 | 中等 | GPT-3/4, LLaMA |
| 200K+ | 短 | 大 | 多语言、代码密集 |

**权衡**：词表大 → 序列短 → 推理快，但词表层参数量大、训练更难收敛。

### 常见陷阱

| 问题 | 说明 | 解决 |
|------|------|------|
| **空格敏感** | "hello" vs "▁hello"（带空格）是不同 token | 统一输入格式 |
| **Unicode 陷阱** | "é" 可以是 `\u00e9`（单个字符）或 `e + ́`（组合） | Unicode 规范化 |
| **数字分裂** | "12345" 可能被分成 ["12", "345"] | 注意数字处理方式 |
| **中文效率** | 中文常一字多 token，长文本序列爆炸 | 使用大词表或多语言优化词表 |

---

## 七、面试高频考点

**Q1: BPE 和 WordPiece 的区别？**

**A**: 都是子词算法，合并策略不同：BPE 合并频率最高的字符对；WordPiece 选择使训练数据似然提升最大的合并。实践中效果差异不大，BPE 更流行。

**Q2: 为什么 LLM 要用子词而非整词？**

**A**: ① 词表可控（整词表几十万+）② 避免 OOV（生僻词/专有名词）③ 形态丰富的语言（德语、土耳其语）中子词能捕获词根/词缀规律。

**Q3: SentencePiece 为什么把空格当 token？**

**A**: 让模型学习到哪里该加空格，对代码生成（缩进敏感）和多语言（空格规则不同）很重要。`▁` 表示词首空格，无标记表示词内/词尾。

**Q4: 中文在 Tokenizer 中有什么问题？**

**A**: 中文无空格分隔，传统词级分词需要先分词器再 Tokenizer（误差累积）。BPE 直接从字符学起，但中文常用字 3K+，导致同样文本 token 数是英文 2-3 倍，序列更长、推理更慢。

**Q5: 为什么不同模型的 "token" 不等价？**

**A**: 不同词表是独立训练的（训练数据、算法、目标词表大小都不同）。GPT-4 的 token 12345 和 LLaMA 的 token 12345 完全不同含义。跨模型比较 token 数无意义。

---

## 导航
➡️ [[02-Transformer架构全解]] | 🏠 [[../README|主页]]
