---
tags: [LLM, Prompt Engineering, CoT, Few-shot, 思维链, 提示工程]
aliases:
  - Prompt Engineering
  - 提示工程
  - Chain-of-Thought
  - 思维链
  - Few-shot Prompting
phase: 4
---

# 01 - Prompt Engineering

> **学习目标**：掌握 Prompt 设计的核心原则与高级技巧（Few-shot、CoT、角色提示等），理解 Prompt 对 LLM 输出的影响机制，建立系统化的 Prompt 优化方法论。

> [!info] 🔗 关联知识
> - In-Context Learning $\to$ [[../3.Transformer/05-GPT系列与自回归生成]]
> - RAG 中的 Prompt 设计 $\to$ [[02-RAG检索增强生成]]
> - Agent 中的工具调用提示 $\to$ [[04-Agent与工具调用]]
> - RLHF 对 Prompt 遵循能力的影响 $\to$ [[05-对齐技术(RLHF-DPO)]]

---

## 一、Prompt 为什么重要

### 1.1 LLM 是"提示驱动"的

LLM 根据输入的上下文（prompt）生成续写。**同一个模型，不同的 prompt 可以得到完全不同的结果**。

```
❌ "翻译这个句子"
→ 模型不知道翻译什么、从什么语言到什么语言

✅ "将以下英文翻译为中文，保持原文语气：\n\nThe weather is lovely today."
→ "今天天气真好。"
```

### 1.2 Prompt 的组成要素

| 要素 | 作用 | 示例 |
|------|------|------|
| **角色/身份** | 设定模型的行为模式 | "你是一位资深 Python 工程师" |
| **任务指令** | 明确要做什么 | "请分析以下代码的性能问题" |
| **上下文** | 提供背景信息 | 代码片段、文档、对话历史 |
| **输出格式** | 规定输出结构 | "用 JSON 格式输出"、"分三点回答" |
| **示例** | Few-shot 示范 | 输入→输出的示例对 |
| **约束** | 限制输出范围 | "不超过100字"、"只回答是或否" |

---

## 二、核心技巧

### 2.1 Zero-shot Prompting

不给示例，直接描述任务：

```
请将以下评论分类为"正面"或"负面"：

评论："这家餐厅的服务态度非常好，菜品也很美味"
分类：
```

**适用场景**：简单任务，模型已有足够先验知识。

### 2.2 Few-shot Prompting

在 prompt 中提供几个示例：

```
将英文产品名翻译为中文：

iPhone → 苹果手机
MacBook → 苹果笔记本
AirPods → 苹果耳机
Galaxy Watch →
```

**要点**：
- 示例数量通常 2-5 个
- 示例应覆盖边界情况和多样性
- 示例格式要与期望输出一致

### 2.3 Chain-of-Thought (CoT)

让模型**展示推理过程**，而不仅输出答案：

```
Q: 一个商店有 23 个苹果，卖了 20 个后又进了 6 个，现在有多少？

❌ 直接回答: 9

✅ CoT 提示:
"请一步一步思考：
1. 初始有 23 个苹果
2. 卖了 20 个：23 - 20 = 3 个
3. 又进了 6 个：3 + 6 = 9 个
答案：9 个"
```

**触发 CoT 的方式**：
- 显式：`"Let's think step by step"`
- 示例中包含推理步骤（Few-shot CoT）

### 2.4 Self-Consistency

对同一问题用 CoT 生成多个推理路径，取多数票结果：

```
路径 1: ... → 答案 A
路径 2: ... → 答案 B
路径 3: ... → 答案 A
路径 4: ... → 答案 A
最终答案: A（3/4 投票）
```

通过 temperature > 0 采样生成多样化的推理路径。

### 2.5 角色提示 (Role Prompting)

```
System: 你是一位有 20 年经验的网络安全专家。
        请从安全角度审查以下代码，识别潜在的安全漏洞。
        输出格式：
        - 漏洞描述
        - 严重等级（高/中/低）
        - 修复建议
```

---

## 三、高级技巧

### 3.1 结构化输出

```
请分析以下文本的情感，以 JSON 格式输出：
{
  "sentiment": "正面/负面/中性",
  "confidence": 0.0-1.0,
  "keywords": ["关键词1", "关键词2"]
}

文本："虽然价格贵了点，但产品质量确实不错"
```

### 3.2 思维树 (Tree of Thoughts, ToT)

对复杂问题，让模型生成多个候选方案，评估每个方案，选择最优路径：

```
问题：<复杂问题>

请生成 3 个不同的解决思路：
思路 1: ...
思路 2: ...
思路 3: ...

请评估每个思路的可行性（1-10分），然后深入展开最优思路。
```

### 3.3 ReAct：推理 + 行动

交替进行推理（Thought）和行动（Action），适合需要外部工具的场景：

```
Question: 2024年奥运会在哪个城市举办？

Thought: 我需要查找2024年奥运会的举办城市
Action: search("2024 Olympics host city")
Observation: 2024年夏季奥运会在巴黎举办
Thought: 我找到了答案
Answer: 2024年奥运会在巴黎举办
```

---

## 四、Prompt 优化方法论

### 4.1 迭代优化流程

```
1. 明确任务 → 写初始 Prompt
2. 测试多个输入 → 收集失败案例
3. 分析失败原因 → 修改 Prompt
4. 重复 2-3 直到满意
```

### 4.2 常见失败模式与修复

| 失败模式 | 原因 | 修复方法 |
|----------|------|----------|
| **输出格式不对** | 格式要求不明确 | 给出明确的格式示例 |
| **回答太笼统** | 缺少具体约束 | 添加"请具体说明..."、限定范围 |
| **幻觉** | 模型缺乏相关知识 | 在 prompt 中提供参考资料（RAG） |
| **不遵循指令** | 指令过于复杂 | 拆分为多步骤，或使用编号列表 |
| **推理错误** | 直接输出结果 | 添加 CoT 提示 |

### 4.3 Prompt 模板设计原则

| 原则 | 说明 |
|------|------|
| **明确性** | 避免歧义，用精确的动词（"列举"、"比较"、"解释"） |
| **分隔** | 用 `---`、`"""` 或 XML 标签分隔不同部分 |
| **正面表述** | 说"做什么"而非"不做什么" |
| **渐进复杂** | 先从简单 prompt 开始，逐步增加约束 |

---

## 五、代码示例：批量 Prompt 测试

```python
from openai import OpenAI

client = OpenAI()

def test_prompt(system_prompt, test_cases):
    """批量测试 prompt 效果"""
    results = []
    for user_input, expected in test_cases:
        response = client.chat.completions.create(
            model="gpt-4",
            messages=[
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": user_input}
            ],
            temperature=0  # 确定性输出，便于测试
        )
        output = response.choices[0].message.content
        passed = expected.lower() in output.lower()
        results.append({
            "input": user_input,
            "output": output,
            "expected": expected,
            "passed": passed
        })
    
    accuracy = sum(r["passed"] for r in results) / len(results)
    print(f"Accuracy: {accuracy:.1%}")
    return results

# 测试情感分类 prompt
test_cases = [
    ("这个产品太棒了！", "正面"),
    ("服务态度很差", "负面"),
    ("还行吧，一般般", "中性"),
]

prompt_v1 = "对用户输入进行情感分类，只输出：正面、负面、中性"
results = test_prompt(prompt_v1, test_cases)
```

---

## 六、常见问题

**Q1: Prompt Engineering 会被淘汰吗？模型越来越智能，还需要精心设计 prompt 吗？**

**A**: 简单场景下的 prompt 工程确实在弱化（模型越来越能理解模糊指令）。但在生产环境中，**精确控制输出格式、降低幻觉、优化成本**仍然需要系统化的 prompt 设计。更可能演变为"prompt 自动优化"（如 DSPy）。

**Q2: System prompt 和 User prompt 有什么区别？**

**A**: System prompt 设定模型的"角色"和全局行为准则，对整个对话生效；User prompt 是每轮的具体请求。System prompt 通常优先级更高，但不是绝对的（取决于模型训练方式）。

**Q3: Few-shot 示例越多越好吗？**

**A**: 不一定。过多示例：(1) 消耗 context window；(2) 可能引入噪声；(3) 增加推理成本。通常 3-5 个精选示例足够。关键是示例的**质量和多样性**。

---

## 七、关键要点总结

| 要点 | 内容 |
|------|------|
| Prompt 要素 | 角色 + 指令 + 上下文 + 格式 + 示例 + 约束 |
| Few-shot | 2-5 个高质量示例，覆盖边界情况 |
| CoT | "一步一步思考"，显著提升推理任务表现 |
| Self-Consistency | 多路径投票，提高推理准确率 |
| 迭代优化 | 测试→分析失败→修改→重测 |

---

## 导航
⬅️ [[../3.Transformer/06-Scaling-Laws]] | ➡️ [[02-RAG检索增强生成]] | 🏠 [[../README|主页]]
