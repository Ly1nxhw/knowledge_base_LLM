---
tags:
  - Frontend
  - AI
  - Chat UI
  - Markdown
  - 流式渲染
aliases:
  - AI Chat UI
  - 流式打字机
  - Markdown渲染
  - 代码高亮
phase: 5
---

# 03 - AI Chat UI 实战

> **学习目标**：构建一个完整的 AI Chat 界面，包括流式打字机效果、Markdown 渲染、代码高亮、消息管理。

> [!info] 🔗 关联知识
> - 流式请求 → [[02-前端流式请求(SSE)|fetch streaming]]
> - React/Vue → 组件设计
> - LLM API → [[04-前端调用LLM-API模式|Function Calling]]

---

## 一、Chat UI 架构

```
┌─────────────────────────────┐
│          Header              │
│  模型选择 | 对话标题 | 设置   │
├─────────────────────────────┤
│                              │
│  ┌─────────────────────┐     │
│  │ 🤖 AI 消息           │     │  ← Markdown 渲染
│  │ (流式打字机效果)      │     │     + 代码高亮
│  └─────────────────────┘     │
│                              │
│  ┌─────────────────────┐     │
│  │ 👤 用户消息           │     │
│  └─────────────────────┘     │
│                              │
│  ┌─────────────────────┐     │
│  │ 🤖 AI 正在输入...     │     │  ← 流式渲染中
│  │ ████████░░░░░        │     │
│  └─────────────────────┘     │
│                              │
├─────────────────────────────┤
│  📎 | [输入消息...] | 发送 ➤  │  ← 输入区
└─────────────────────────────┘
```

---

## 二、核心数据结构

```typescript
interface Message {
    id: string
    role: 'user' | 'assistant' | 'system'
    content: string
    createdAt: number
    status?: 'pending' | 'streaming' | 'done' | 'error'
}

interface Conversation {
    id: string
    title: string
    messages: Message[]
    model: string
    createdAt: number
    updatedAt: number
}
```

---

## 三、Markdown 渲染 + 代码高亮

```tsx
// 推荐库：react-markdown + rehype-highlight / shiki
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import rehypeHighlight from 'rehype-highlight'

function MessageContent({ content }: { content: string }) {
    return (
        <ReactMarkdown
            remarkPlugins={[remarkGfm]}       // 表格/删除线/任务列表
            rehypePlugins={[rehypeHighlight]}  // 代码高亮
            components={{
                // 自定义代码块渲染
                code({ className, children, ...props }) {
                    const match = /language-(\w+)/.exec(className || '')
                    const isInline = !match
                    
                    if (isInline) {
                        return <code className="inline-code" {...props}>{children}</code>
                    }
                    
                    return (
                        <div className="code-block">
                            <div className="code-header">
                                <span>{match[1]}</span>
                                <CopyButton text={String(children)} />
                            </div>
                            <pre><code className={className} {...props}>{children}</code></pre>
                        </div>
                    )
                },
            }}
        >
            {content}
        </ReactMarkdown>
    )
}
```

```tsx
// 复制按钮
function CopyButton({ text }: { text: string }) {
    const [copied, setCopied] = useState(false)
    
    async function handleCopy() {
        await navigator.clipboard.writeText(text)
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
    }
    
    return (
        <button onClick={handleCopy} className="copy-btn">
            {copied ? '✅ 已复制' : '📋 复制'}
        </button>
    )
}
```

---

## 四、流式打字机效果

```tsx
function StreamingMessage({ content, isStreaming }: { content: string; isStreaming: boolean }) {
    const endRef = useRef<HTMLDivElement>(null)
    
    // 自动滚动到底部
    useEffect(() => {
        if (isStreaming) {
            endRef.current?.scrollIntoView({ behavior: 'smooth' })
        }
    }, [content, isStreaming])
    
    return (
        <div className="message assistant">
            <MessageContent content={content} />
            {isStreaming && <span className="cursor">▊</span>}
            <div ref={endRef} />
        </div>
    )
}
```

```css
/* 闪烁光标 */
.cursor {
    animation: blink 1s infinite;
    color: var(--primary);
}

@keyframes blink {
    0%, 50% { opacity: 1; }
    51%, 100% { opacity: 0; }
}
```

---

## 五、完整 Chat 组件（React 示例）

```tsx
function ChatView() {
    const [messages, setMessages] = useState<Message[]>([])
    const [input, setInput] = useState('')
    const { content, loading, send, abort } = useStreamChat()
    
    async function handleSend() {
        if (!input.trim() || loading) return
        
        const userMsg: Message = {
            id: crypto.randomUUID(),
            role: 'user',
            content: input.trim(),
            createdAt: Date.now(),
            status: 'done',
        }
        
        const assistantMsg: Message = {
            id: crypto.randomUUID(),
            role: 'assistant',
            content: '',
            createdAt: Date.now(),
            status: 'streaming',
        }
        
        setMessages(prev => [...prev, userMsg, assistantMsg])
        setInput('')
        
        await send([
            ...messages.map(m => ({ role: m.role, content: m.content })),
            { role: 'user', content: input.trim() },
        ])
        
        // 流完成后更新状态
        setMessages(prev =>
            prev.map(m =>
                m.id === assistantMsg.id
                    ? { ...m, content, status: 'done' }
                    : m
            )
        )
    }
    
    // 实时更新流式消息
    useEffect(() => {
        if (!loading) return
        setMessages(prev =>
            prev.map(m =>
                m.status === 'streaming' ? { ...m, content } : m
            )
        )
    }, [content, loading])
    
    return (
        <div className="chat-container">
            <div className="messages">
                {messages.map(msg => (
                    <div key={msg.id} className={`message ${msg.role}`}>
                        {msg.role === 'assistant' ? (
                            <StreamingMessage content={msg.content} isStreaming={msg.status === 'streaming'} />
                        ) : (
                            <div className="user-content">{msg.content}</div>
                        )}
                    </div>
                ))}
            </div>
            
            <div className="input-area">
                <textarea
                    value={input}
                    onChange={e => setInput(e.target.value)}
                    onKeyDown={e => {
                        if (e.key === 'Enter' && !e.shiftKey) {
                            e.preventDefault()
                            handleSend()
                        }
                    }}
                    placeholder="输入消息... (Shift+Enter 换行)"
                    rows={1}
                />
                {loading ? (
                    <button onClick={abort} className="btn-stop">⏹ 停止</button>
                ) : (
                    <button onClick={handleSend} disabled={!input.trim()}>发送 ➤</button>
                )}
            </div>
        </div>
    )
}
```

---

## 六、UX 细节

| 细节 | 实现 |
|------|------|
| 自动滚动 | 流式输出时 `scrollIntoView`，用户手动滚动时暂停 |
| 停止生成 | AbortController 取消请求 |
| 重新生成 | 删除最后一条 AI 消息，重新 send |
| 消息编辑 | 编辑用户消息后重新从该点生成 |
| 代码复制 | 代码块右上角复制按钮 |
| 键盘快捷键 | Enter 发送、Shift+Enter 换行 |
| 空状态 | 显示示例问题/快捷指令 |

---

## 七、常见面试题

### Q1: 如何处理流式 Markdown 渲染的不完整标记？

流式输出时 Markdown 可能不完整（如 `**bold` 缺少关闭标记）。方案：
- 使用容错的 Markdown 解析器
- 延迟渲染（积累一定量再解析）
- 正则补全未闭合的标记

### Q2: 聊天记录如何持久化？

- **简单方案**：localStorage / IndexedDB
- **完整方案**：后端存储（PostgreSQL + 对话 ID）
- **混合方案**：本地缓存 + 定期同步到服务端

---

## 导航

⬅️ [[02-前端流式请求(SSE)]] | ➡️ [[04-前端调用LLM-API模式]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
