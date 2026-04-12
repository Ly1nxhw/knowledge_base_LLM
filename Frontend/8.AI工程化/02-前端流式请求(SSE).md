---
tags:
  - Frontend
  - SSE
  - EventSource
  - WebSocket
  - 流式请求
aliases:
  - SSE
  - EventSource
  - 流式渲染
  - Server-Sent Events
phase: 5
---

# 02 - 前端流式请求 (SSE)

> **学习目标**：掌握 Server-Sent Events 和 fetch streaming 实现流式响应，理解与 WebSocket 的区别，以及在 AI Chat 中的应用。

> [!info] 🔗 关联知识
> - JS 异步 → [[../1.JavaScript进阶/03-事件循环(EventLoop)与异步|async/await]]
> - AI Chat UI → [[03-AI-Chat-UI实战|流式打字机效果]]
> - Node.js → [[../5.Node.js与服务端/02-Express与Koa框架|Express]]

---

## 一、SSE vs WebSocket vs HTTP

| | SSE | WebSocket | HTTP 轮询 |
|---|-----|-----------|----------|
| 方向 | 服务端 → 客户端（单向） | 双向 | 客户端 → 服务端 |
| 协议 | HTTP | ws:// | HTTP |
| 自动重连 | ✅ 内置 | ❌ 需手动 | — |
| 二进制 | ❌ 仅文本 | ✅ | ✅ |
| 适用场景 | AI 流式响应、通知推送 | 聊天、实时协作 | 简单轮询 |
| 复杂度 | 低 | 中 | 低 |

---

## 二、EventSource (SSE 原生 API)

### 2.1 服务端

```typescript
// Express 服务端
app.get('/api/stream', (req, res) => {
    res.setHeader('Content-Type', 'text/event-stream')
    res.setHeader('Cache-Control', 'no-cache')
    res.setHeader('Connection', 'keep-alive')
    
    // 发送事件
    let count = 0
    const interval = setInterval(() => {
        res.write(`data: ${JSON.stringify({ count: count++, time: Date.now() })}\n\n`)
        
        if (count > 10) {
            res.write('event: done\ndata: finished\n\n')
            clearInterval(interval)
            res.end()
        }
    }, 1000)
    
    req.on('close', () => clearInterval(interval))
})
```

### 2.2 客户端

```typescript
const source = new EventSource('/api/stream')

// 默认 message 事件
source.onmessage = (event) => {
    const data = JSON.parse(event.data)
    console.log('收到:', data)
}

// 自定义事件
source.addEventListener('done', () => {
    console.log('流结束')
    source.close()
})

// 错误处理 + 自动重连
source.onerror = (event) => {
    console.error('SSE 错误，将自动重连')
}
```

> **EventSource 的限制**：只支持 GET 请求、不能自定义 headers（如 Authorization）。对于需要 POST + 自定义 headers 的 AI API 场景，需要用 fetch streaming。

---

## 三、Fetch Streaming（AI 场景首选）

### 3.1 基础实现

```typescript
async function fetchStream(prompt: string, onChunk: (text: string) => void) {
    const response = await fetch('/api/chat', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({ prompt }),
    })
    
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    if (!response.body) throw new Error('No response body')
    
    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    
    while (true) {
        const { done, value } = await reader.read()
        if (done) break
        
        const chunk = decoder.decode(value, { stream: true })
        onChunk(chunk)
    }
}

// 使用
await fetchStream('你好', (chunk) => {
    messageDiv.textContent += chunk  // 逐字显示
})
```

### 3.2 解析 SSE 格式（OpenAI 兼容）

```typescript
// OpenAI API 返回的是 SSE 格式的 stream
async function* streamChat(messages: Message[]): AsyncGenerator<string> {
    const response = await fetch('https://api.openai.com/v1/chat/completions', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${API_KEY}`,
        },
        body: JSON.stringify({
            model: 'gpt-4',
            messages,
            stream: true,
        }),
    })
    
    const reader = response.body!.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    
    while (true) {
        const { done, value } = await reader.read()
        if (done) break
        
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || '' // 保留不完整的行
        
        for (const line of lines) {
            if (line.startsWith('data: ')) {
                const data = line.slice(6)
                if (data === '[DONE]') return
                
                try {
                    const json = JSON.parse(data)
                    const content = json.choices[0]?.delta?.content
                    if (content) yield content
                } catch { /* 忽略解析错误 */ }
            }
        }
    }
}

// 使用 async generator
for await (const chunk of streamChat(messages)) {
    setAnswer(prev => prev + chunk)
}
```

### 3.3 Vue Composable 封装

```typescript
// composables/useStreamChat.ts
export function useStreamChat() {
    const content = ref('')
    const loading = ref(false)
    const error = ref<Error | null>(null)
    let abortController: AbortController | null = null
    
    async function send(messages: Message[]) {
        abortController?.abort()
        abortController = new AbortController()
        
        content.value = ''
        loading.value = true
        error.value = null
        
        try {
            const response = await fetch('/api/chat', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ messages }),
                signal: abortController.signal,
            })
            
            const reader = response.body!.getReader()
            const decoder = new TextDecoder()
            
            while (true) {
                const { done, value } = await reader.read()
                if (done) break
                content.value += decoder.decode(value, { stream: true })
            }
        } catch (e) {
            if ((e as Error).name !== 'AbortError') {
                error.value = e as Error
            }
        } finally {
            loading.value = false
        }
    }
    
    function abort() {
        abortController?.abort()
    }
    
    return { content: readonly(content), loading, error, send, abort }
}
```

### 3.4 React Hook 封装

```typescript
function useStreamChat() {
    const [content, setContent] = useState('')
    const [loading, setLoading] = useState(false)
    const abortRef = useRef<AbortController>()
    
    async function send(messages: Message[]) {
        abortRef.current?.abort()
        abortRef.current = new AbortController()
        
        setContent('')
        setLoading(true)
        
        try {
            const response = await fetch('/api/chat', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ messages }),
                signal: abortRef.current.signal,
            })
            
            const reader = response.body!.getReader()
            const decoder = new TextDecoder()
            
            while (true) {
                const { done, value } = await reader.read()
                if (done) break
                const chunk = decoder.decode(value, { stream: true })
                setContent(prev => prev + chunk)
            }
        } catch { /* ... */ }
        finally { setLoading(false) }
    }
    
    const abort = () => abortRef.current?.abort()
    
    return { content, loading, send, abort }
}
```

---

## 四、Node.js 服务端 SSE 转发

```typescript
// 代理 OpenAI API，避免前端暴露 API Key
app.post('/api/chat', async (req, res) => {
    res.setHeader('Content-Type', 'text/event-stream')
    res.setHeader('Cache-Control', 'no-cache')
    
    const response = await fetch('https://api.openai.com/v1/chat/completions', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${process.env.OPENAI_API_KEY}`,
        },
        body: JSON.stringify({
            ...req.body,
            stream: true,
        }),
    })
    
    // 直接转发流
    const reader = response.body!.getReader()
    while (true) {
        const { done, value } = await reader.read()
        if (done) break
        res.write(value)
    }
    res.end()
})
```

---

## 五、常见面试题

### Q1: SSE 和 WebSocket 什么时候用哪个？

- **SSE**：服务端单向推送（AI 流式回复、通知、实时日志）
- **WebSocket**：双向通信（聊天室、协作编辑、游戏）

### Q2: fetch streaming 的浏览器兼容性？

所有现代浏览器都支持 `ReadableStream`。IE 不支持（已淘汰）。

### Q3: 如何处理流式响应中的错误？

在 `reader.read()` 循环中 try/catch，配合 AbortController 实现超时和取消。

---

## 导航

⬅️ [[01-Vite原理与构建优化]] | ➡️ [[03-AI-Chat-UI实战]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
