---
tags: [LLM, 代码实战, RAG, LoRA, Agent, Prompt, 工程化]
aliases:
  - LLM 工程实战
  - RAG 实战
  - LoRA 微调实战
  - Agent 实战
phase: 4
---

# 04 - LLM 工程化实战

> 对应笔记：[[../4.大模型工程化实践/01-Prompt-Engineering]] ~ [[../4.大模型工程化实践/06-推理优化与部署]]

---

## 实战 1：Prompt Engineering 系统化测试

```python
"""
Prompt 模板管理 + 批量测试框架
依赖: pip install openai
"""
from dataclasses import dataclass
from typing import Optional
import json, time

# ===== Prompt 模板系统 =====
@dataclass
class PromptTemplate:
    name: str
    system: str
    user_template: str  # 用 {variable} 占位
    temperature: float = 0.0
    
    def render(self, **kwargs) -> str:
        return self.user_template.format(**kwargs)

# 情感分类模板
sentiment_v1 = PromptTemplate(
    name="sentiment_v1",
    system="你是一个情感分类器。只输出：正面、负面、中性。不要解释。",
    user_template="分类以下文本的情感：\n\n{text}",
)

sentiment_v2 = PromptTemplate(
    name="sentiment_v2",
    system="""你是一个精确的情感分析器。
规则：
1. 只输出 JSON 格式: {{"sentiment": "正面/负面/中性", "confidence": 0.0-1.0}}
2. 不要输出其他任何内容""",
    user_template="分析：{text}",
)

# ===== 批量测试 =====
test_cases = [
    {"text": "这家餐厅服务态度非常好，菜品美味", "expected": "正面"},
    {"text": "快递太慢了，包装也破了", "expected": "负面"},
    {"text": "今天周三", "expected": "中性"},
    {"text": "虽然贵了点，但质量确实不错", "expected": "正面"},
    {"text": "说好的三天到货结果等了一周", "expected": "负面"},
]

def evaluate_prompt(template: PromptTemplate, cases: list, client=None) -> dict:
    """评估 Prompt 模板的准确率"""
    results = {"correct": 0, "total": len(cases), "details": []}
    
    for case in cases:
        user_msg = template.render(**{k: v for k, v in case.items() if k != "expected"})
        
        if client:
            response = client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[
                    {"role": "system", "content": template.system},
                    {"role": "user", "content": user_msg}
                ],
                temperature=template.temperature
            )
            output = response.choices[0].message.content
        else:
            output = f"[模拟] {case['expected']}"  # 无 API key 时的模拟
        
        passed = case["expected"] in output
        results["correct"] += int(passed)
        results["details"].append({
            "input": case["text"],
            "expected": case["expected"],
            "output": output,
            "passed": passed
        })
    
    results["accuracy"] = results["correct"] / results["total"]
    return results

# 对比测试
for template in [sentiment_v1, sentiment_v2]:
    result = evaluate_prompt(template, test_cases)
    print(f"\n模板: {template.name}")
    print(f"准确率: {result['accuracy']:.1%} ({result['correct']}/{result['total']})")
    for d in result["details"]:
        status = "✅" if d["passed"] else "❌"
        print(f"  {status} {d['input'][:20]}... → {d['output'][:30]}")
```

---

## 实战 2：Chain-of-Thought 推理对比

```python
"""
对比 Zero-shot / Few-shot / CoT 在数学推理任务上的表现
依赖: pip install openai
"""

math_problems = [
    {"q": "一个水池有两个进水管，A管每小时进5吨水，B管每小时进3吨水，水池容量40吨。两管同时开，多久注满？",
     "a": "5"},
    {"q": "小明买了3支铅笔和2本笔记本，共花了11元。已知每支铅笔1元，每本笔记本多少钱？",
     "a": "4"},
    {"q": "一列火车长200米，以每秒20米的速度通过一座800米的桥，需要多少秒？",
     "a": "50"},
]

# 三种 Prompt 策略
prompts = {
    "zero_shot": {
        "system": "解答数学题，只输出最终数字答案。",
        "user": "{question}"
    },
    "few_shot": {
        "system": "解答数学题，只输出最终数字答案。",
        "user": """示例1：
问：一瓶水3元，买5瓶多少钱？
答：15

示例2：
问：一个长方形长8cm宽5cm，面积是多少平方厘米？
答：40

问：{question}
答："""
    },
    "cot": {
        "system": "你是一位数学老师。请一步一步分析问题，最后用「答案：X」格式给出数字答案。",
        "user": """请一步一步思考：

{question}"""
    }
}

def test_strategy(strategy_name, prompt_cfg, problems, client=None):
    print(f"\n{'='*50}")
    print(f"策略: {strategy_name}")
    print(f"{'='*50}")
    correct = 0
    for p in problems:
        user_msg = prompt_cfg["user"].format(question=p["q"])
        if client:
            resp = client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[
                    {"role": "system", "content": prompt_cfg["system"]},
                    {"role": "user", "content": user_msg}
                ],
                temperature=0
            )
            output = resp.choices[0].message.content
        else:
            output = f"[模拟] 答案：{p['a']}"
        
        is_correct = p["a"] in output
        correct += int(is_correct)
        status = "✅" if is_correct else "❌"
        print(f"  {status} Q: {p['q'][:30]}...")
        print(f"     A: {output[:80]}...")
    print(f"  准确率: {correct}/{len(problems)}")

for name, cfg in prompts.items():
    test_strategy(name, cfg, math_problems)
```

---

## 实战 3：完整 RAG Pipeline

```python
"""
完整的 RAG 系统实现
依赖: pip install chromadb sentence-transformers openai
"""
import chromadb
from sentence_transformers import SentenceTransformer
import hashlib

# ===== 1. 文档准备与切分 =====
class SimpleChunker:
    def __init__(self, chunk_size=300, overlap=50):
        self.chunk_size = chunk_size
        self.overlap = overlap
    
    def chunk(self, text: str, source: str = "") -> list[dict]:
        words = text.split()
        chunks = []
        start = 0
        while start < len(words):
            end = start + self.chunk_size
            chunk_text = " ".join(words[start:end])
            chunk_id = hashlib.md5(chunk_text.encode()).hexdigest()[:12]
            chunks.append({
                "id": chunk_id,
                "text": chunk_text,
                "source": source,
                "start_idx": start
            })
            start += self.chunk_size - self.overlap
        return chunks

# ===== 2. 向量存储 =====
class VectorStore:
    def __init__(self, collection_name="rag_demo", embedding_model="all-MiniLM-L6-v2"):
        self.encoder = SentenceTransformer(embedding_model)
        self.client = chromadb.Client()  # 内存模式
        self.collection = self.client.get_or_create_collection(
            name=collection_name,
            metadata={"hnsw:space": "cosine"}
        )
    
    def add_documents(self, chunks: list[dict]):
        texts = [c["text"] for c in chunks]
        ids = [c["id"] for c in chunks]
        metadatas = [{"source": c["source"], "start_idx": c["start_idx"]} for c in chunks]
        embeddings = self.encoder.encode(texts).tolist()
        self.collection.add(
            ids=ids, documents=texts, embeddings=embeddings, metadatas=metadatas
        )
        print(f"已索引 {len(chunks)} 个文档块")
    
    def search(self, query: str, top_k: int = 3) -> list[dict]:
        query_emb = self.encoder.encode([query]).tolist()
        results = self.collection.query(
            query_embeddings=query_emb, n_results=top_k
        )
        return [
            {"text": doc, "source": meta["source"], "score": 1 - dist}
            for doc, meta, dist in zip(
                results["documents"][0],
                results["metadatas"][0],
                results["distances"][0]
            )
        ]

# ===== 3. RAG 生成 =====
class RAGPipeline:
    PROMPT_TEMPLATE = """基于以下参考资料回答用户问题。
如果资料中没有相关信息，请明确说明"根据现有资料无法回答"。
请在回答中引用来源（如 [来源1]）。

参考资料：
{context}

用户问题：{question}

回答："""
    
    def __init__(self, vector_store: VectorStore, llm_client=None):
        self.store = vector_store
        self.client = llm_client
    
    def answer(self, question: str, top_k: int = 3) -> dict:
        # 检索
        results = self.store.search(question, top_k=top_k)
        
        # 组装上下文
        context_parts = []
        for i, r in enumerate(results):
            context_parts.append(f"[来源{i+1}] (相似度: {r['score']:.3f}, 文件: {r['source']})\n{r['text']}")
        context = "\n---\n".join(context_parts)
        
        # 生成
        prompt = self.PROMPT_TEMPLATE.format(context=context, question=question)
        
        if self.client:
            response = self.client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[{"role": "user", "content": prompt}],
                temperature=0
            )
            answer = response.choices[0].message.content
        else:
            answer = f"[模拟回答] 根据检索到的 {len(results)} 条资料..."
        
        return {
            "question": question,
            "answer": answer,
            "sources": results,
            "prompt_tokens": len(prompt.split())
        }

# ===== 4. 演示 =====
def demo():
    # 模拟文档
    documents = {
        "transformer.md": """Transformer 是 2017 年由 Google 提出的深度学习架构。
它完全基于注意力机制，抛弃了 RNN 和 CNN。核心创新包括 Scaled Dot-Product Attention
和 Multi-Head Attention。Transformer 使用 Encoder-Decoder 结构，每层包含
Self-Attention 和 Feed-Forward Network 两个子层，配合残差连接和 LayerNorm。
原始论文 Attention Is All You Need 在机器翻译任务上取得了 SOTA 结果。""",
        
        "rag.md": """RAG（检索增强生成）是一种结合检索和生成的技术。它先从外部知识库
中检索与用户问题相关的文档，然后将检索到的文档作为上下文提供给 LLM 进行生成。
RAG 的优势包括：减少幻觉、支持知识更新、可溯源。典型的 RAG Pipeline 包括
文档切分、Embedding、向量检索、Prompt 组装和 LLM 生成五个步骤。""",
        
        "lora.md": """LoRA（Low-Rank Adaptation）是微软提出的参数高效微调方法。
核心思想是将权重更新分解为两个低秩矩阵的乘积 ΔW = BA，其中 B 和 A 的秩 r
远小于原始维度。这样只需训练约 0.1% 的参数就能达到接近全量微调的效果。
QLoRA 在 LoRA 的基础上进一步将基座模型量化到 4-bit，使得消费级 GPU
也能微调 7B 参数的大模型。"""
    }
    
    # 索引
    chunker = SimpleChunker(chunk_size=50, overlap=10)
    store = VectorStore()
    
    for filename, text in documents.items():
        chunks = chunker.chunk(text, source=filename)
        store.add_documents(chunks)
    
    # 查询
    rag = RAGPipeline(store)
    
    questions = [
        "什么是 Transformer？",
        "RAG 有什么优势？",
        "LoRA 的核心原理是什么？",
        "如何训练一个 CNN 模型？",  # 知识库中没有的问题
    ]
    
    for q in questions:
        print(f"\n{'='*60}")
        result = rag.answer(q)
        print(f"Q: {result['question']}")
        print(f"A: {result['answer']}")
        print(f"Sources: {[s['source'] + f' ({s[\"score\"]:.3f})' for s in result['sources']]}")

demo()
```

---

## 实战 4：LoRA 微调完整流程

```python
"""
使用 PEFT + TRL 进行 LoRA/QLoRA 微调
依赖: pip install torch transformers peft trl datasets bitsandbytes accelerate
"""
import torch
from datasets import Dataset
from transformers import (
    AutoModelForCausalLM, AutoTokenizer,
    BitsAndBytesConfig, TrainingArguments
)
from peft import LoraConfig, get_peft_model, prepare_model_for_kbit_training
from trl import SFTTrainer

# ===== 1. 准备训练数据 =====
train_data = [
    {"instruction": "解释什么是机器学习", "output": "机器学习是人工智能的一个分支，它让计算机通过数据自动学习模式和规律，而无需显式编程。核心思想是从数据中学习，然后对新数据做出预测或决策。"},
    {"instruction": "什么是过拟合？如何避免？", "output": "过拟合是指模型在训练集上表现很好但在新数据上表现差的现象。避免方法包括：1) 增加训练数据 2) 正则化（L1/L2/Dropout）3) 早停 4) 数据增强 5) 使用更简单的模型。"},
    {"instruction": "解释梯度下降算法", "output": "梯度下降是一种优化算法，通过沿损失函数梯度的反方向迭代更新参数来最小化损失。公式为 θ = θ - α∇L(θ)，其中 α 是学习率。变体包括 SGD、Momentum、Adam 等。"},
    # 实际训练需要数千条数据
]

def format_instruction(sample):
    return f"### 指令\n{sample['instruction']}\n\n### 回答\n{sample['output']}"

dataset = Dataset.from_list(train_data)
dataset = dataset.map(lambda x: {"text": format_instruction(x)})

# ===== 2. 加载模型（QLoRA 4-bit）=====
MODEL_NAME = "Qwen/Qwen2-0.5B"  # 用小模型演示，实际可换为 7B/13B

bnb_config = BitsAndBytesConfig(
    load_in_4bit=True,
    bnb_4bit_quant_type="nf4",
    bnb_4bit_compute_dtype=torch.bfloat16,
    bnb_4bit_use_double_quant=True,
)

tokenizer = AutoTokenizer.from_pretrained(MODEL_NAME, trust_remote_code=True)
tokenizer.pad_token = tokenizer.eos_token

model = AutoModelForCausalLM.from_pretrained(
    MODEL_NAME,
    quantization_config=bnb_config,
    device_map="auto",
    trust_remote_code=True,
)
model = prepare_model_for_kbit_training(model)

# ===== 3. 配置 LoRA =====
lora_config = LoraConfig(
    r=16,
    lora_alpha=32,
    target_modules=["q_proj", "k_proj", "v_proj", "o_proj",
                    "gate_proj", "up_proj", "down_proj"],
    lora_dropout=0.05,
    bias="none",
    task_type="CAUSAL_LM",
)

model = get_peft_model(model, lora_config)
model.print_trainable_parameters()

# ===== 4. 训练 =====
training_args = TrainingArguments(
    output_dir="./lora-output",
    num_train_epochs=3,
    per_device_train_batch_size=2,
    gradient_accumulation_steps=4,
    learning_rate=2e-4,
    warmup_ratio=0.03,
    lr_scheduler_type="cosine",
    logging_steps=5,
    save_strategy="epoch",
    bf16=True,
    optim="paged_adamw_8bit",  # 分页优化器
    max_grad_norm=0.3,
)

trainer = SFTTrainer(
    model=model,
    args=training_args,
    train_dataset=dataset,
    tokenizer=tokenizer,
    max_seq_length=512,
)

# trainer.train()  # 取消注释开始训练

# ===== 5. 推理测试 =====
def generate_answer(model, tokenizer, instruction, max_new_tokens=256):
    prompt = f"### 指令\n{instruction}\n\n### 回答\n"
    inputs = tokenizer(prompt, return_tensors="pt").to(model.device)
    
    with torch.no_grad():
        outputs = model.generate(
            **inputs,
            max_new_tokens=max_new_tokens,
            temperature=0.7,
            top_p=0.9,
            do_sample=True,
            repetition_penalty=1.1,
        )
    
    response = tokenizer.decode(outputs[0][inputs['input_ids'].shape[1]:],
                                 skip_special_tokens=True)
    return response

# print(generate_answer(model, tokenizer, "什么是 Transformer？"))

# ===== 6. 保存与合并 =====
# 保存 LoRA 适配器（几十 MB）
# model.save_pretrained("./lora-adapter")
# tokenizer.save_pretrained("./lora-adapter")

# 合并回基座（可选）
# merged = model.merge_and_unload()
# merged.save_pretrained("./merged-model")
```

---

## 实战 5：Function Calling Agent

```python
"""
从零实现一个支持 Function Calling 的 Agent 循环
依赖: pip install openai
"""
import json
from typing import Callable

# ===== 工具注册器 =====
class ToolRegistry:
    def __init__(self):
        self.tools: dict[str, Callable] = {}
        self.schemas: list[dict] = []
    
    def register(self, name: str, description: str, parameters: dict):
        """装饰器，注册工具函数"""
        def decorator(func):
            self.tools[name] = func
            self.schemas.append({
                "type": "function",
                "function": {
                    "name": name,
                    "description": description,
                    "parameters": parameters
                }
            })
            return func
        return decorator
    
    def execute(self, name: str, args: dict) -> str:
        if name not in self.tools:
            return f"错误：未知工具 '{name}'"
        try:
            result = self.tools[name](**args)
            return json.dumps(result, ensure_ascii=False) if isinstance(result, (dict, list)) else str(result)
        except Exception as e:
            return f"执行错误：{e}"

# ===== 注册工具 =====
registry = ToolRegistry()

@registry.register(
    name="calculate",
    description="计算数学表达式",
    parameters={
        "type": "object",
        "properties": {
            "expression": {"type": "string", "description": "数学表达式，如 '2+3*4'"}
        },
        "required": ["expression"]
    }
)
def calculate(expression: str) -> float:
    # 安全的数学表达式计算
    allowed = set("0123456789+-*/.() ")
    if not all(c in allowed for c in expression):
        raise ValueError("不安全的表达式")
    return eval(expression)

@registry.register(
    name="get_current_time",
    description="获取当前日期和时间",
    parameters={"type": "object", "properties": {}}
)
def get_current_time() -> str:
    from datetime import datetime
    return datetime.now().strftime("%Y-%m-%d %H:%M:%S")

@registry.register(
    name="search_knowledge",
    description="搜索知识库中的信息",
    parameters={
        "type": "object",
        "properties": {
            "query": {"type": "string", "description": "搜索关键词"}
        },
        "required": ["query"]
    }
)
def search_knowledge(query: str) -> dict:
    # 模拟知识库搜索
    kb = {
        "transformer": "Transformer 是 Google 2017 年提出的架构，基于 Self-Attention 机制。",
        "rag": "RAG 是检索增强生成，结合检索和生成来减少大模型幻觉。",
        "lora": "LoRA 是低秩适配微调方法，只训练约 0.1% 参数。",
    }
    results = [(k, v) for k, v in kb.items() if query.lower() in k.lower()]
    return {"results": results if results else "未找到相关信息"}

# ===== Agent 循环 =====
class Agent:
    def __init__(self, registry: ToolRegistry, client=None, model="gpt-4o-mini"):
        self.registry = registry
        self.client = client
        self.model = model
        self.max_turns = 5
    
    def run(self, user_message: str, verbose: bool = True) -> str:
        messages = [
            {"role": "system", "content": "你是一个智能助手，可以使用工具来回答问题。"},
            {"role": "user", "content": user_message}
        ]
        
        for turn in range(self.max_turns):
            if verbose:
                print(f"\n--- Turn {turn + 1} ---")
            
            if self.client:
                response = self.client.chat.completions.create(
                    model=self.model,
                    messages=messages,
                    tools=self.registry.schemas,
                    tool_choice="auto"
                )
                msg = response.choices[0].message
            else:
                # 模拟响应
                if turn == 0 and "计算" in user_message:
                    msg = type('Msg', (), {
                        'content': None,
                        'tool_calls': [type('TC', (), {
                            'id': 'call_1',
                            'function': type('F', (), {
                                'name': 'calculate',
                                'arguments': '{"expression": "15 + 27 * 3"}'
                            })()
                        })()]
                    })()
                else:
                    msg = type('Msg', (), {
                        'content': f"根据工具调用结果，答案是 96。",
                        'tool_calls': None
                    })()
            
            # 无工具调用 → 返回最终答案
            if not msg.tool_calls:
                if verbose:
                    print(f"Agent: {msg.content}")
                return msg.content
            
            # 执行工具调用
            messages.append(msg)
            for call in msg.tool_calls:
                func_name = call.function.name
                func_args = json.loads(call.function.arguments)
                
                if verbose:
                    print(f"🔧 调用工具: {func_name}({func_args})")
                
                result = self.registry.execute(func_name, func_args)
                
                if verbose:
                    print(f"📋 返回结果: {result}")
                
                messages.append({
                    "role": "tool",
                    "tool_call_id": call.id,
                    "content": result
                })
        
        return "达到最大轮次限制"

# ===== 测试 =====
agent = Agent(registry)
print("=" * 60)
print("测试: 计算 15 + 27 * 3")
agent.run("帮我计算 15 + 27 * 3 等于多少")

print("\n" + "=" * 60)
print("测试: 知识库搜索")
agent.run("搜索知识库中关于 transformer 的信息")
```

---

## 实战 6：模型量化与推理性能对比

```python
"""
对比不同量化精度下的推理速度和显存占用
依赖: pip install torch transformers bitsandbytes accelerate
"""
import torch
import time
from transformers import AutoModelForCausalLM, AutoTokenizer, BitsAndBytesConfig

MODEL_NAME = "Qwen/Qwen2-0.5B"  # 小模型演示
PROMPT = "Explain the concept of attention mechanism in transformers:"
MAX_TOKENS = 100

def measure_inference(model, tokenizer, prompt, max_tokens, n_runs=3):
    """测量推理速度和显存"""
    inputs = tokenizer(prompt, return_tensors="pt").to(model.device)
    
    # Warmup
    with torch.no_grad():
        model.generate(**inputs, max_new_tokens=10)
    
    # 测量
    times = []
    for _ in range(n_runs):
        torch.cuda.synchronize() if torch.cuda.is_available() else None
        start = time.perf_counter()
        with torch.no_grad():
            outputs = model.generate(**inputs, max_new_tokens=max_tokens, do_sample=False)
        torch.cuda.synchronize() if torch.cuda.is_available() else None
        times.append(time.perf_counter() - start)
    
    n_tokens = outputs.shape[1] - inputs['input_ids'].shape[1]
    avg_time = sum(times) / len(times)
    
    mem_gb = torch.cuda.max_memory_allocated() / 1e9 if torch.cuda.is_available() else 0
    
    return {
        "tokens_generated": n_tokens,
        "total_time": avg_time,
        "tokens_per_sec": n_tokens / avg_time,
        "gpu_memory_gb": mem_gb,
    }

def load_and_benchmark(name, model_name, quant_config=None):
    print(f"\n{'='*50}")
    print(f"加载模型: {name}")
    
    tokenizer = AutoTokenizer.from_pretrained(model_name, trust_remote_code=True)
    
    kwargs = {"device_map": "auto", "trust_remote_code": True}
    if quant_config:
        kwargs["quantization_config"] = quant_config
    
    model = AutoModelForCausalLM.from_pretrained(model_name, **kwargs)
    
    # 模型大小
    param_bytes = sum(p.nelement() * p.element_size() for p in model.parameters())
    print(f"模型大小: {param_bytes / 1e9:.2f} GB")
    
    result = measure_inference(model, tokenizer, PROMPT, MAX_TOKENS)
    print(f"生成 {result['tokens_generated']} tokens in {result['total_time']:.2f}s")
    print(f"速度: {result['tokens_per_sec']:.1f} tokens/s")
    if result['gpu_memory_gb'] > 0:
        print(f"GPU 显存: {result['gpu_memory_gb']:.2f} GB")
    
    del model
    torch.cuda.empty_cache() if torch.cuda.is_available() else None
    return result

# 对比测试（需要 GPU）
if torch.cuda.is_available():
    configs = [
        ("FP16", None),
        ("INT8", BitsAndBytesConfig(load_in_8bit=True)),
        ("INT4 (NF4)", BitsAndBytesConfig(
            load_in_4bit=True, bnb_4bit_quant_type="nf4",
            bnb_4bit_compute_dtype=torch.bfloat16
        )),
    ]
    
    results = {}
    for name, cfg in configs:
        results[name] = load_and_benchmark(name, MODEL_NAME, cfg)
    
    # 汇总
    print(f"\n{'='*60}")
    print(f"{'精度':<15} {'速度 (tok/s)':<15} {'显存 (GB)':<12}")
    print(f"{'='*60}")
    for name, r in results.items():
        print(f"{name:<15} {r['tokens_per_sec']:<15.1f} {r['gpu_memory_gb']:<12.2f}")
else:
    print("⚠️ 未检测到 GPU，跳过量化对比。请在有 GPU 的环境中运行。")
```

---

## 实战 7：vLLM 部署与 OpenAI 兼容 API

```python
"""
使用 vLLM 部署 LLM 并通过 OpenAI 兼容 API 调用
依赖: pip install vllm openai
"""

# ===== 启动 vLLM 服务 (在终端运行) =====
"""
python -m vllm.entrypoints.openai.api_server \
    --model Qwen/Qwen2-0.5B-Instruct \
    --host 0.0.0.0 \
    --port 8000 \
    --max-model-len 2048 \
    --gpu-memory-utilization 0.9
"""

# ===== 客户端调用 =====
from openai import OpenAI

def call_local_llm():
    client = OpenAI(
        base_url="http://localhost:8000/v1",
        api_key="not-needed"  # vLLM 默认不需要 key
    )
    
    # 单轮对话
    response = client.chat.completions.create(
        model="Qwen/Qwen2-0.5B-Instruct",
        messages=[
            {"role": "system", "content": "你是一个有用的助手。"},
            {"role": "user", "content": "解释什么是 Transformer"}
        ],
        temperature=0.7,
        max_tokens=256,
    )
    print(response.choices[0].message.content)
    
    # 流式输出
    print("\n--- 流式输出 ---")
    stream = client.chat.completions.create(
        model="Qwen/Qwen2-0.5B-Instruct",
        messages=[{"role": "user", "content": "用三句话解释 RAG"}],
        stream=True,
        max_tokens=128,
    )
    for chunk in stream:
        if chunk.choices[0].delta.content:
            print(chunk.choices[0].delta.content, end="", flush=True)
    print()

# ===== 批量推理 + 吞吐量测试 =====
import time, asyncio

async def benchmark_throughput(client, n_requests=20):
    """异步批量请求，测试吞吐量"""
    import aiohttp
    
    prompts = [f"用一句话解释概念{i}" for i in range(n_requests)]
    
    start = time.perf_counter()
    
    tasks = []
    for p in prompts:
        resp = client.chat.completions.create(
            model="Qwen/Qwen2-0.5B-Instruct",
            messages=[{"role": "user", "content": p}],
            max_tokens=64,
        )
        tasks.append(resp)
    
    elapsed = time.perf_counter() - start
    total_tokens = sum(r.usage.completion_tokens for r in tasks)
    
    print(f"请求数: {n_requests}")
    print(f"总耗时: {elapsed:.2f}s")
    print(f"吞吐量: {n_requests / elapsed:.1f} req/s")
    print(f"总 tokens: {total_tokens}, 速度: {total_tokens / elapsed:.1f} tok/s")

# call_local_llm()  # 需要先启动 vLLM 服务
```

---

## 导航
⬅️ [[03-Transformer实战]] | 🏠 [[../README|主页]]
