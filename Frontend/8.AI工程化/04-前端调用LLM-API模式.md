---
tags:
  - Frontend
  - AI
  - LLM
  - OpenAI
  - Function Calling
  - Agent
aliases:
  - LLM API
  - OpenAI SDK
  - Function Calling
  - Agent UI
phase: 5
---

# 04 - 前端调用 LLM API 模式

> **学习目标**：掌握 OpenAI SDK 使用、流式响应处理、Function Calling 机制、Agent UI 架构。

> [!info] 🔗 关联知识
> - 流式请求 → [[02-前端流式请求(SSE)|fetch streaming]]
> - Chat UI → [[03-AI-Chat-UI实战|组件架构]]
> - Node.js API → [[../5.Node.js与服务端/05-REST与GraphQL-API设计|API 设计]]

---

## 一、OpenAI SDK 基础

### 1.1 Node.js 服务端调用

```typescript
// ⚠️ API Key 只能在服务端使用！
import OpenAI from 'openai'

const openai = new OpenAI({
    apiKey: process.env.OPENAI_API_KEY,
    baseURL: process.env.OPENAI_BASE_URL, // 可选：自定义代理
})

// 非流式调用
async function chat(messages: OpenAI.ChatCompletionMessageParam[]) {
    const completion = await openai.chat.completions.create({
        model: 'gpt-4',
        messages,
        temperature: 0.7,
        max_tokens: 2000,
    })
    
    return completion.choices[0].message.content
}

// 流式调用
async function* streamChat(messages: OpenAI.ChatCompletionMessageParam[]) {
    const stream = await openai.chat.completions.create({
        model: 'gpt-4',
        messages,
        stream: true,
    })
    
    for await (const chunk of stream) {
        const content = chunk.choices[0]?.delta?.content
        if (content) yield content
    }
}
```

### 1.2 API 路由（Next.js）

```typescript
// app/api/chat/route.ts
import OpenAI from 'openai'

const openai = new OpenAI()

export async function POST(req: Request) {
    const { messages } = await req.json()
    
    const stream = await openai.chat.completions.create({
        model: 'gpt-4',
        messages,
        stream: true,
    })
    
    // 将 OpenAI stream 转为 Web ReadableStream
    const encoder = new TextEncoder()
    const readable = new ReadableStream({
        async start(controller) {
            for await (const chunk of stream) {
                const content = chunk.choices[0]?.delta?.content
                if (content) {
                    controller.enqueue(encoder.encode(content))
                }
            }
            controller.close()
        },
    })
    
    return new Response(readable, {
        headers: { 'Content-Type': 'text/plain; charset=utf-8' },
    })
}
```

---

## 二、Function Calling（工具调用）

### 2.1 定义工具

```typescript
const tools: OpenAI.ChatCompletionTool[] = [
    {
        type: 'function',
        function: {
            name: 'get_weather',
            description: '获取指定城市的天气信息',
            parameters: {
                type: 'object',
                properties: {
                    city: { type: 'string', description: '城市名称' },
                    unit: { type: 'string', enum: ['celsius', 'fahrenheit'] },
                },
                required: ['city'],
            },
        },
    },
    {
        type: 'function',
        function: {
            name: 'search_products',
            description: '搜索商品',
            parameters: {
                type: 'object',
                properties: {
                    query: { type: 'string', description: '搜索关键词' },
                    maxPrice: { type: 'number', description: '最高价格' },
                },
                required: ['query'],
            },
        },
    },
]
```

### 2.2 处理工具调用循环

```typescript
async function chatWithTools(userMessage: string) {
    const messages: OpenAI.ChatCompletionMessageParam[] = [
        { role: 'user', content: userMessage },
    ]
    
    while (true) {
        const response = await openai.chat.completions.create({
            model: 'gpt-4',
            messages,
            tools,
        })
        
        const choice = response.choices[0]
        messages.push(choice.message)
        
        // 如果没有工具调用，返回最终结果
        if (choice.finish_reason !== 'tool_calls' || !choice.message.tool_calls) {
            return choice.message.content
        }
        
        // 执行工具调用
        for (const toolCall of choice.message.tool_calls) {
            const args = JSON.parse(toolCall.function.arguments)
            let result: string
            
            switch (toolCall.function.name) {
                case 'get_weather':
                    result = JSON.stringify(await getWeather(args.city))
                    break
                case 'search_products':
                    result = JSON.stringify(await searchProducts(args.query, args.maxPrice))
                    break
                default:
                    result = JSON.stringify({ error: 'Unknown function' })
            }
            
            // 将工具结果加入消息
            messages.push({
                role: 'tool',
                tool_call_id: toolCall.id,
                content: result,
            })
        }
        // 循环继续，让 AI 根据工具结果生成最终回复
    }
}
```

### 2.3 前端显示工具调用

```tsx
function ToolCallDisplay({ toolCalls }: { toolCalls: ToolCall[] }) {
    return (
        <div className="tool-calls">
            {toolCalls.map(call => (
                <div key={call.id} className="tool-call">
                    <div className="tool-header">
                        🔧 调用工具: <code>{call.function.name}</code>
                    </div>
                    <pre className="tool-args">
                        {JSON.stringify(JSON.parse(call.function.arguments), null, 2)}
                    </pre>
                    {call.result && (
                        <div className="tool-result">
                            ✅ 结果: <pre>{call.result}</pre>
                        </div>
                    )}
                </div>
            ))}
        </div>
    )
}
```

---

## 三、Vercel AI SDK（简化方案）

```bash
npm install ai @ai-sdk/openai
```

```tsx
// app/api/chat/route.ts — 极简 API
import { openai } from '@ai-sdk/openai'
import { streamText } from 'ai'

export async function POST(req: Request) {
    const { messages } = await req.json()
    
    const result = streamText({
        model: openai('gpt-4'),
        messages,
    })
    
    return result.toDataStreamResponse()
}
```

```tsx
// 前端 — useChat hook
'use client'
import { useChat } from 'ai/react'

export default function Chat() {
    const { messages, input, handleInputChange, handleSubmit, isLoading, stop } = useChat()
    
    return (
        <div>
            {messages.map(m => (
                <div key={m.id} className={m.role}>
                    <MessageContent content={m.content} />
                </div>
            ))}
            
            <form onSubmit={handleSubmit}>
                <input value={input} onChange={handleInputChange} placeholder="Ask something..." />
                {isLoading ? (
                    <button type="button" onClick={stop}>Stop</button>
                ) : (
                    <button type="submit">Send</button>
                )}
            </form>
        </div>
    )
}
```

---

## 四、Agent UI 模式

```
用户输入 → AI 思考 → 工具调用 → 获取结果 → AI 继续思考 → 最终回复

UI 需要展示：
1. 用户消息
2. AI 思考过程（可折叠）
3. 工具调用详情（参数 + 结果）
4. 最终回复（Markdown）
5. 中间状态（Loading、Error）
```

```typescript
// Agent 消息类型
type AgentStep =
    | { type: 'thinking'; content: string }
    | { type: 'tool_call'; name: string; args: Record<string, any>; result?: string }
    | { type: 'response'; content: string }
    | { type: 'error'; message: string }

interface AgentMessage {
    id: string
    role: 'user' | 'assistant'
    steps: AgentStep[]     // AI 消息包含多个步骤
    createdAt: number
}
```

---

## 五、安全与最佳实践

| 实践 | 说明 |
|------|------|
| API Key 不放前端 | 通过后端 API 代理调用 |
| 限速 | 限制每用户请求频率 |
| Token 计费 | 前端显示 token 使用量 |
| 内容审核 | 调用前后过滤敏感内容 |
| 错误处理 | 超时、限额、模型不可用 |
| 取消请求 | AbortController 让用户可以停止生成 |
| 上下文管理 | 历史消息截断，避免超过 token 上限 |

---

## 六、常见面试题

### Q1: Function Calling 的流程是什么？

1. 发送消息 + tools 定义给 AI
2. AI 决定是否需要调用工具（返回 tool_calls）
3. 前端/后端执行工具函数，获取结果
4. 将结果以 `role: 'tool'` 发回 AI
5. AI 根据工具结果生成最终回复
6. 可能多轮循环（AI 调用多个工具）

### Q2: 如何控制 AI 回复的长度和风格？

- `max_tokens`：控制最大长度
- `temperature`：0-2，越低越确定性
- `system` message：角色设定和输出格式要求
- `response_format`：强制 JSON 输出

### Q3: 前端如何处理 token 上限？

- 计算 token 数（tiktoken 库）
- 超过上限时截断早期消息
- 保留 system prompt + 最近 N 轮对话
- 使用摘要压缩历史上下文

---

## 导航

⬅️ [[03-AI-Chat-UI实战]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
