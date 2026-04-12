---
tags:
  - Frontend
  - Next.js
  - SSR
  - SSG
  - ISR
  - Streaming
aliases:
  - 渲染策略
  - SSR
  - SSG
  - ISR
  - Server Components
phase: 3
---

# 02 - 渲染策略 (SSR / SSG / ISR)

> **学习目标**：理解 Next.js 的四种渲染策略、Streaming 流式渲染、Hydration 原理。

> [!info] 🔗 关联知识
> - Next.js 基础 → [[01-Next.js核心概念与路由|App Router]]
> - Vue SSR → [[../3.Vue3核心/06-性能优化实战|SSR/SSG]]
> - 浏览器渲染 → [[../0.Web基础/06-浏览器渲染原理|关键渲染路径]]

---

## 一、四种渲染策略

```
                        构建时 ←─────────────────→ 请求时
                        
SSG (Static)            ████                        
ISR (Incremental)       ████───────revalidate───────
SSR (Server)                                    ████
CSR (Client)                                    ████ (浏览器)
```

| 策略 | 渲染时机 | 适用场景 | 性能 |
|------|---------|---------|------|
| **SSG** | 构建时 | 博客、文档、营销页 | ⭐⭐⭐⭐⭐ |
| **ISR** | 构建时 + 定时重验证 | 电商产品页、新闻 | ⭐⭐⭐⭐ |
| **SSR** | 每次请求 | 个性化内容、实时数据 | ⭐⭐⭐ |
| **CSR** | 浏览器 | 高交互 SPA 部分 | ⭐⭐ |

---

## 二、在 App Router 中实现

### 2.1 SSG — 静态生成（默认）

```tsx
// 默认就是 SSG（如果没有动态数据）
export default function About() {
    return <h1>关于我们</h1>
}

// 动态路由的 SSG：generateStaticParams
export async function generateStaticParams() {
    const posts = await getAllPosts()
    return posts.map((post) => ({ slug: post.slug }))
}

export default async function BlogPost({ params }: { params: { slug: string } }) {
    const post = await getPost(params.slug)
    return <article>{post.content}</article>
}
```

### 2.2 ISR — 增量静态再生

```tsx
// 通过 revalidate 控制缓存时间
export const revalidate = 60 // 每 60 秒重新验证

export default async function ProductPage({ params }: { params: { id: string } }) {
    const product = await fetch(`https://api.example.com/products/${params.id}`, {
        next: { revalidate: 60 }, // 也可以在 fetch 级别设置
    }).then(r => r.json())
    
    return <div>{product.name} - ¥{product.price}</div>
}
```

### 2.3 SSR — 服务端渲染

```tsx
// 强制每次请求都重新渲染
export const dynamic = 'force-dynamic' // 或在 fetch 中 cache: 'no-store'

export default async function Dashboard() {
    const data = await fetch('https://api.example.com/dashboard', {
        cache: 'no-store', // 不缓存 = SSR
    }).then(r => r.json())
    
    return <DashboardView data={data} />
}
```

### 2.4 CSR — 客户端渲染

```tsx
'use client'
import { useState, useEffect } from 'react'

// 纯客户端渲染（不推荐整页，适合部分组件）
export default function RealTimeChart() {
    const [data, setData] = useState(null)
    
    useEffect(() => {
        const ws = new WebSocket('wss://api.example.com/ws')
        ws.onmessage = (e) => setData(JSON.parse(e.data))
        return () => ws.close()
    }, [])
    
    return <Chart data={data} />
}
```

---

## 三、Streaming 流式渲染

```
传统 SSR:
  服务端渲染完整 HTML ──────────────────→ 浏览器显示

Streaming:
  服务端发送 shell ──→ 浏览器先显示骨架
  服务端发送 chunk1 ──→ 填充区域 1
  服务端发送 chunk2 ──→ 填充区域 2
```

```tsx
// loading.tsx 自动启用 Streaming
// app/dashboard/loading.tsx
export default function Loading() {
    return <DashboardSkeleton />
}

// 手动控制 Streaming 边界
import { Suspense } from 'react'

export default function Dashboard() {
    return (
        <div>
            <h1>Dashboard</h1>
            
            {/* 这部分立即渲染 */}
            <WelcomeBanner />
            
            {/* 这些部分独立流式传输 */}
            <Suspense fallback={<StatsSkeleton />}>
                <Stats />    {/* 异步获取数据 */}
            </Suspense>
            
            <Suspense fallback={<ChartSkeleton />}>
                <RevenueChart />    {/* 独立加载 */}
            </Suspense>
            
            <Suspense fallback={<TableSkeleton />}>
                <RecentOrders />    {/* 独立加载 */}
            </Suspense>
        </div>
    )
}

// 每个 async 组件独立获取数据
async function Stats() {
    const stats = await fetchStats() // 可能需要 2s
    return <StatsCards data={stats} />
}
```

---

## 四、Hydration（水合）

```
服务端 HTML ──→ 浏览器显示（用户看到内容）
     ↓
下载 JS bundle
     ↓
React hydration ──→ 绑定事件处理器，组件变为可交互
```

```tsx
// 常见 hydration 错误
// ❌ 服务端和客户端渲染结果不一致
function BadComponent() {
    return <p>{Date.now()}</p> // 服务端和客户端时间不同！
}

// ✅ 使用 useEffect 处理客户端专属逻辑
function GoodComponent() {
    const [time, setTime] = useState<string>('')
    useEffect(() => {
        setTime(new Date().toLocaleString())
    }, [])
    return <p>{time || 'Loading...'}</p>
}

// ✅ 或使用 suppressHydrationWarning
<time suppressHydrationWarning>{new Date().toLocaleString()}</time>
```

---

## 五、缓存层级

```
Next.js 有 4 层缓存：

1. Request Memoization  — 同一渲染中去重 fetch
2. Data Cache           — 跨请求缓存 fetch 结果
3. Full Route Cache     — 缓存整个路由的 HTML + RSC Payload
4. Router Cache         — 客户端缓存已访问的路由
```

| 缓存 | 位置 | 控制 |
|------|------|------|
| Request Memo | 服务端（单次请求） | 自动（相同 URL） |
| Data Cache | 服务端（跨请求） | `revalidate` / `cache: 'no-store'` |
| Full Route | 服务端（CDN） | `dynamic` / `revalidate` |
| Router Cache | 客户端（浏览器） | `router.refresh()` |

---

## 六、常见面试题

### Q1: SSR 和 SSG 怎么选？

- 数据不常变 + SEO 需要 → **SSG**（博客、文档）
- 数据偶尔变 + SEO 需要 → **ISR**（产品页、新闻）
- 数据每次不同 + SEO 需要 → **SSR**（搜索结果、个人主页）
- 不需要 SEO + 高交互 → **CSR**（后台管理、实时图表）

### Q2: Streaming 的好处？

减少 TTFB（Time To First Byte），用户更快看到内容。慢的数据源不会阻塞整个页面渲染。

---

## 导航

⬅️ [[01-Next.js核心概念与路由]] | ➡️ [[03-数据获取与Server-Actions]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
