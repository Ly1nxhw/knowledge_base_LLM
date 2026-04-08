---
tags: [LLM, RAG, 检索增强生成, 向量数据库, Embedding, 语义检索]
aliases:
  - RAG检索增强生成
  - RAG
  - Retrieval-Augmented Generation
  - 向量检索
phase: 4
---

# 02 - RAG 检索增强生成

> **学习目标**：理解 RAG 的架构与工作流程，掌握文档切分、Embedding、向量检索、Prompt 组装的完整 Pipeline，了解 RAG 的优化策略和评估方法。

> [!info] 🔗 关联知识
> - Prompt 设计 $\to$ [[01-Prompt-Engineering]]
> - Embedding 原理 $\to$ [[../3.Transformer/04-BERT与预训练]]
> - Fine-tuning 对比 $\to$ [[03-Fine-tuning(LoRA-QLoRA)]]
> - Agent 中的知识检索 $\to$ [[04-Agent与工具调用]]

---

## 一、为什么需要 RAG

### 1.1 LLM 的固有局限

| 问题 | 说明 |
|------|------|
| **知识截止** | 训练数据有截止日期，不知道最新信息 |
| **幻觉** | 对不确定的内容倾向于"编造"看似合理的答案 |
| **领域知识** | 缺少企业内部文档、专业数据库等私有知识 |
| **不可溯源** | 无法指出信息来源，无法验证真实性 |

### 1.2 RAG 的核心思想

**先检索，再生成**：从外部知识库中检索相关文档，将其作为上下文提供给 LLM，让模型基于真实信息回答。

```
用户问题 → 向量检索 → 找到相关文档 → 组装 Prompt → LLM 生成 → 答案（附来源）
```

### 1.3 RAG vs Fine-tuning

| 维度 | RAG | Fine-tuning |
|------|-----|-------------|
| **知识更新** | 实时（更新文档即可） | 需要重新训练 |
| **成本** | 低（无需训练） | 高（GPU + 数据标注） |
| **可溯源** | ✅ 可指出来源文档 | ❌ 知识融入参数 |
| **适用场景** | 事实性问答、文档搜索 | 风格/格式/行为调整 |
| **组合使用** | 两者可以组合：Fine-tune 提升模型能力 + RAG 提供知识 |

---

## 二、RAG Pipeline 全流程

### 2.1 离线索引阶段

```
原始文档 → 文档解析 → 文本切分 → Embedding → 存入向量数据库
```

### 2.2 在线查询阶段

```
用户问题 → Query Embedding → 向量检索 → 取 Top-K 文档 → 组装 Prompt → LLM → 回答
```

---

## 三、文档切分 (Chunking)

### 3.1 为什么要切分

- LLM 的 context window 有限（4K~128K tokens）
- 整篇文档塞入 prompt 效率低、噪声多
- 向量检索在段落级别效果最好

### 3.2 常用策略

| 策略 | 做法 | 适用场景 |
|------|------|----------|
| **固定大小** | 每 500 token 切一段，重叠 50 token | 通用场景，简单可靠 |
| **按段落/章节** | 根据 Markdown 标题、换行符切分 | 结构化文档 |
| **语义切分** | 用 Embedding 相似度检测语义边界 | 无明确结构的长文本 |
| **递归切分** | 先按大章节切，不够再按段落切 | LangChain 默认策略 |

### 3.3 关键参数

| 参数 | 建议值 | 说明 |
|------|--------|------|
| **chunk_size** | 200-1000 tokens | 太小丢失上下文，太大引入噪声 |
| **chunk_overlap** | chunk_size 的 10-20% | 避免语义在切分点被截断 |

---

## 四、Embedding 与向量检索

### 4.1 Embedding 模型

将文本映射为稠密向量，语义相似的文本在向量空间中距离近。

| 模型 | 维度 | 特点 |
|------|------|------|
| OpenAI text-embedding-3-small | 1536 | 商用，效果好 |
| BGE (BAAI) | 768/1024 | 开源，中文效果优秀 |
| E5-mistral-7b-instruct | 4096 | 大模型级别 Embedding |
| GTE-Qwen2 | 1536 | 阿里开源，多语言 |

### 4.2 向量数据库

| 数据库 | 特点 | 适用场景 |
|--------|------|----------|
| **Chroma** | 轻量，纯 Python | 原型开发、小规模 |
| **FAISS** | Meta 开源，高性能 | 大规模本地部署 |
| **Milvus** | 分布式，生产级 | 企业级部署 |
| **Qdrant** | Rust 实现，高性能 | 生产级，支持丰富过滤 |
| **Pinecone** | 全托管 SaaS | 不想运维的团队 |

### 4.3 检索策略

| 策略 | 说明 |
|------|------|
| **向量相似度** | 余弦相似度 / L2 距离，捕捉语义 |
| **关键词检索** | BM25，捕捉精确匹配 |
| **混合检索** | 向量 + 关键词，融合排序（推荐） |
| **重排序** | 用 Cross-Encoder 对初筛结果精排 |

---

## 五、Prompt 组装

### 5.1 基本模板

```
基于以下参考资料回答用户问题。如果资料中没有相关信息，请明确说明"根据现有资料无法回答"。

参考资料：
---
{chunk_1}
---
{chunk_2}
---
{chunk_3}

用户问题：{question}

回答：
```

### 5.2 设计要点

| 要点 | 说明 |
|------|------|
| **明确指令** | 告诉模型"只基于参考资料回答" |
| **处理无知** | 明确指示模型在信息不足时说"不知道" |
| **来源引用** | 要求模型引用具体来源（如 [文档1]） |
| **格式控制** | 规定输出格式（列表、JSON 等） |

---

## 六、RAG 优化策略

### 6.1 检索优化

| 策略 | 做法 |
|------|------|
| **Query 改写** | 用 LLM 改写用户问题，使其更适合检索 |
| **HyDE** | 让 LLM 先生成假设答案，用假设答案去检索 |
| **多路召回** | 对原始问题和改写问题分别检索，合并结果 |
| **元数据过滤** | 结合文档类型、日期等元数据预过滤 |

### 6.2 生成优化

| 策略 | 做法 |
|------|------|
| **重排序** | 用 Cross-Encoder 对 Top-K 结果精排，再取 Top-N |
| **上下文压缩** | 从检索文档中提取与问题最相关的句子 |
| **迭代检索** | 根据初步回答，再次检索补充信息 |
| **引用验证** | 让模型标注每句话的来源，便于人工核查 |

### 6.3 Advanced RAG 架构

```
用户问题
   ↓
Query 分析（分类：简单/复杂/多跳）
   ↓
┌─ 简单问题 → 单次检索 → 回答
├─ 复杂问题 → 多次检索 + 推理链 → 回答
└─ 多跳问题 → 分解子问题 → 逐个检索 → 综合回答
```

---

## 七、评估方法

### 7.1 检索评估

| 指标 | 公式 | 含义 |
|------|------|------|
| **Recall@K** | 检索到的相关文档数 / 总相关文档数 | 召回率 |
| **MRR** | $\frac{1}{|Q|}\sum_{i}\frac{1}{\text{rank}_i}$ | 第一个正确结果的排名倒数 |
| **NDCG** | 归一化折损累积增益 | 考虑排序质量 |

### 7.2 生成评估

| 指标 | 说明 |
|------|------|
| **Faithfulness** | 回答是否忠实于检索到的文档（无幻觉） |
| **Relevance** | 回答是否与问题相关 |
| **Completeness** | 回答是否完整覆盖了问题 |

> 可使用 RAGAS 框架自动化评估。

---

## 八、代码示例：最小 RAG Pipeline

```python
from langchain.text_splitter import RecursiveCharacterTextSplitter
from langchain_community.vectorstores import Chroma
from langchain_community.embeddings import HuggingFaceEmbeddings
from langchain.schema import Document

# 1. 文档切分
docs = [Document(page_content="LLaMA 是 Meta 开发的开源大模型..."),
        Document(page_content="RAG 通过检索外部知识来增强生成...")]

splitter = RecursiveCharacterTextSplitter(
    chunk_size=500, chunk_overlap=50
)
chunks = splitter.split_documents(docs)

# 2. Embedding + 存入向量数据库
embeddings = HuggingFaceEmbeddings(model_name="BAAI/bge-small-zh-v1.5")
vectordb = Chroma.from_documents(chunks, embeddings)

# 3. 检索
query = "什么是 RAG？"
results = vectordb.similarity_search(query, k=3)

# 4. 组装 Prompt
context = "\n---\n".join([r.page_content for r in results])
prompt = f"基于以下资料回答问题：\n{context}\n\n问题：{query}\n回答："

# 5. 调用 LLM 生成（伪代码）
# answer = llm.generate(prompt)
```

---

## 九、常见问题

**Q1: RAG 和长上下文模型（如 128K context）是否矛盾？**

**A**: 不矛盾，互补关系。长上下文可以一次性放入更多文档，但：(1) 成本高（attention 是 $O(n^2)$）；(2) "大海捞针"问题——中间位置的信息容易被忽略。RAG 提供精准检索，减少噪声。

**Q2: Embedding 模型需要和生成模型一致吗？**

**A**: 不需要。Embedding 模型专门做语义匹配（如 BGE），生成模型做文本生成（如 GPT-4）。两者各司其职，分别优化。

**Q3: chunk_size 怎么调？**

**A**: 取决于任务：
- **精确问答**（如"X的定义是什么"）：较小 chunk（200-300 tokens），减少噪声
- **综合分析**（如"总结这个项目"）：较大 chunk（500-1000 tokens），保留上下文

---

## 十、关键要点总结

| 要点 | 内容 |
|------|------|
| RAG 目的 | 用外部知识弥补 LLM 的知识截止/幻觉/私有知识缺失 |
| 核心流程 | 切分→Embedding→向量存储→检索→组装Prompt→生成 |
| 切分策略 | 200-1000 tokens，10-20% 重叠，按语义/结构切分 |
| 检索优化 | 混合检索 + 重排序 + Query 改写 |
| 评估 | 检索评估（Recall/MRR）+ 生成评估（Faithfulness/Relevance） |

---

## 导航
⬅️ [[01-Prompt-Engineering]] | ➡️ [[03-Fine-tuning(LoRA-QLoRA)]] | 🏠 [[../README|主页]]
