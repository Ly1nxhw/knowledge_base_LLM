---
tags: [LLM, Agent, Function Calling, ReAct, 工具调用, 多智能体]
aliases:
  - Agent与工具调用
  - LLM Agent
  - Function Calling
  - ReAct
  - 工具使用
phase: 4
---

# 04 - Agent 与工具调用

> **学习目标**：理解 LLM Agent 的架构与工作原理，掌握 Function Calling 机制和 ReAct 推理模式，了解多智能体协作的设计方案。

> [!info] 🔗 关联知识
> - Prompt 设计（ReAct 提示）$\to$ [[01-Prompt-Engineering]]
> - RAG 作为 Agent 的工具 $\to$ [[02-RAG检索增强生成]]
> - GPT 的 In-Context Learning $\to$ [[../3.Transformer/05-GPT系列与自回归生成]]

---

## 一、什么是 LLM Agent

### 1.1 从语言模型到智能体

普通 LLM：输入文本 → 输出文本（纯语言空间）

LLM Agent：**感知 → 推理 → 决策 → 行动 → 观察 → 循环**

```
用户指令
   ↓
[LLM 大脑] ←→ [工具集]
   │               │
   │  调用工具      │  返回结果
   │───────→       │
   │       ←───────│
   ↓
最终回答
```

### 1.2 Agent 的核心组件

| 组件 | 作用 | 示例 |
|------|------|------|
| **LLM（大脑）** | 推理、规划、决策 | GPT-4, Claude |
| **工具 (Tools)** | 与外部世界交互 | 搜索、计算器、API、代码执行 |
| **记忆 (Memory)** | 保持上下文和历史 | 对话历史、长期记忆向量库 |
| **规划 (Planning)** | 分解复杂任务 | 任务拆分、子目标设定 |

---

## 二、Function Calling

### 2.1 机制

LLM 不直接调用函数，而是**输出结构化的函数调用请求**，由外部系统执行后将结果返回。

```
User: "北京今天多少度？"
   ↓
LLM 输出: {"function": "get_weather", "arguments": {"city": "北京"}}
   ↓
系统执行: get_weather("北京") → {"temp": 25, "weather": "晴"}
   ↓
LLM 收到结果: "北京今天 25°C，晴天。"
```

### 2.2 工具定义格式

```json
{
  "name": "get_weather",
  "description": "获取指定城市的当前天气信息",
  "parameters": {
    "type": "object",
    "properties": {
      "city": {
        "type": "string",
        "description": "城市名称，如'北京'"
      }
    },
    "required": ["city"]
  }
}
```

**关键**：工具的 `description` 和参数描述必须清晰准确，LLM 据此决定何时以及如何调用。

### 2.3 并行 Function Calling

一次请求中调用多个独立的工具：

```
User: "比较北京和上海今天的天气"
LLM 输出:
  [{"function": "get_weather", "arguments": {"city": "北京"}},
   {"function": "get_weather", "arguments": {"city": "上海"}}]
→ 并行执行，减少延迟
```

---

## 三、ReAct：推理 + 行动

### 3.1 框架

ReAct (Reasoning + Acting) 交替执行推理和行动：

```
Thought: 我需要查找2024年诺贝尔物理学奖获得者
Action: search("2024 Nobel Prize Physics")
Observation: 2024年诺贝尔物理学奖授予 John Hopfield 和 Geoffrey Hinton
Thought: 找到了答案，Hinton 被称为 AI 教父
Action: finish("2024年诺贝尔物理学奖由 Hopfield 和 Hinton 获得")
```

### 3.2 与纯推理/纯行动的对比

| 方法 | 特点 | 问题 |
|------|------|------|
| **纯推理（CoT）** | 只在语言空间推理 | 无法获取实时信息 |
| **纯行动** | 直接调用工具 | 缺乏规划，可能无效调用 |
| **ReAct** | 推理指导行动，行动提供信息 | 两者互补，效果最佳 |

---

## 四、规划策略

### 4.1 任务分解

将复杂任务拆分为可执行的子步骤：

```
用户: "帮我分析竞品 A 的优劣势并写一份报告"

Agent 规划:
1. 搜索竞品 A 的产品信息
2. 搜索竞品 A 的用户评价
3. 搜索竞品 A 的市场数据
4. 分析优势和劣势
5. 生成报告
```

### 4.2 常见规划模式

| 模式 | 说明 | 适用场景 |
|------|------|----------|
| **线性规划** | 按顺序执行步骤 | 简单流程 |
| **DAG 规划** | 有依赖关系的并行执行 | 多数据源汇总 |
| **迭代规划** | 根据中间结果动态调整计划 | 探索性任务 |
| **反思规划** | 执行后评估结果，必要时回退重试 | 高要求任务 |

---

## 五、记忆系统

### 5.1 短期记忆

对话历史，存储在 context window 中：

| 策略 | 做法 |
|------|------|
| **滑动窗口** | 只保留最近 N 轮对话 |
| **摘要压缩** | 用 LLM 总结历史对话，压缩为摘要 |
| **Token 预算** | 动态管理 context 长度 |

### 5.2 长期记忆

超出 context window 的信息，存储在外部：

| 方案 | 实现 |
|------|------|
| **向量数据库** | 将重要信息 embedding 后存储，按需检索 |
| **结构化存储** | 用户偏好、任务历史存入数据库 |
| **知识图谱** | 实体和关系的结构化表示 |

---

## 六、多智能体协作

### 6.1 为什么需要多 Agent

单个 Agent 处理复杂任务时：
- Prompt 过长，角色混乱
- 错误在长链条中累积
- 不同任务需要不同的专业能力

### 6.2 协作模式

| 模式 | 说明 | 示例 |
|------|------|------|
| **主从式** | 一个 Orchestrator 分配任务给专家 Agent | Manager → Coder + Reviewer + Tester |
| **辩论式** | 多个 Agent 对同一问题给出不同观点 | 正方 vs 反方 → 裁判总结 |
| **流水线** | Agent A 的输出作为 Agent B 的输入 | 研究 → 写作 → 审校 |
| **自治式** | 每个 Agent 独立工作，通过消息队列通信 | 微服务风格 |

---

## 七、代码示例：Function Calling Agent

```python
import json
from openai import OpenAI

client = OpenAI()

# 1. 定义工具
tools = [
    {
        "type": "function",
        "function": {
            "name": "calculate",
            "description": "执行数学计算",
            "parameters": {
                "type": "object",
                "properties": {
                    "expression": {
                        "type": "string",
                        "description": "数学表达式，如 '2 + 3 * 4'"
                    }
                },
                "required": ["expression"]
            }
        }
    },
    {
        "type": "function",
        "function": {
            "name": "search_web",
            "description": "搜索互联网获取实时信息",
            "parameters": {
                "type": "object",
                "properties": {
                    "query": {"type": "string", "description": "搜索关键词"}
                },
                "required": ["query"]
            }
        }
    }
]

# 2. 工具执行函数
def execute_tool(name, args):
    if name == "calculate":
        return str(eval(args["expression"]))  # 生产环境需安全沙箱
    elif name == "search_web":
        return f"搜索结果：关于'{args['query']}'的信息..."
    return "未知工具"

# 3. Agent 循环
def run_agent(user_message, max_turns=5):
    messages = [{"role": "user", "content": user_message}]
    
    for _ in range(max_turns):
        response = client.chat.completions.create(
            model="gpt-4",
            messages=messages,
            tools=tools,
            tool_choice="auto"
        )
        msg = response.choices[0].message
        messages.append(msg)
        
        # 如果没有工具调用，返回最终答案
        if not msg.tool_calls:
            return msg.content
        
        # 执行工具调用
        for call in msg.tool_calls:
            result = execute_tool(
                call.function.name,
                json.loads(call.function.arguments)
            )
            messages.append({
                "role": "tool",
                "tool_call_id": call.id,
                "content": result
            })
    
    return "达到最大轮次限制"

answer = run_agent("计算 (15 + 27) * 3 等于多少")
print(answer)
```

---

## 八、常见问题

**Q1: Agent 容易出错怎么办？**

**A**: 关键策略：
1. **工具描述要精确**：模糊的描述导致错误调用
2. **添加确认步骤**：关键操作前让用户确认
3. **限制权限**：只暴露必要的工具，避免危险操作
4. **错误恢复**：捕获工具执行错误，让 Agent 尝试替代方案

**Q2: Agent 框架该怎么选？**

**A**:
| 框架 | 特点 | 适用 |
|------|------|------|
| **LangChain** | 生态丰富，组件多 | 快速原型，通用场景 |
| **LlamaIndex** | 专注数据/RAG | 知识密集型应用 |
| **AutoGen** | 多 Agent 协作 | 复杂多步骤任务 |
| **CrewAI** | 角色化多 Agent | 团队协作模拟 |

**Q3: Function Calling 和 Prompt 中描述工具有什么区别？**

**A**: Function Calling 是模型原生支持的结构化输出（经过专门训练），输出格式稳定、解析可靠。Prompt 中描述工具依赖模型的指令遵循能力，格式可能不稳定。优先使用原生 Function Calling。

---

## 九、关键要点总结

| 要点 | 内容 |
|------|------|
| Agent 核心 | LLM 大脑 + 工具 + 记忆 + 规划 |
| Function Calling | LLM 输出结构化调用请求，外部执行 |
| ReAct | 推理指导行动，行动提供信息，交替进行 |
| 记忆 | 短期（context）+ 长期（向量库/数据库） |
| 多 Agent | 主从/辩论/流水线模式，分工协作 |

---

## 导航
⬅️ [[03-Fine-tuning(LoRA-QLoRA)]] | ➡️ [[05-对齐技术(RLHF-DPO)]] | 🏠 [[../README|主页]]
