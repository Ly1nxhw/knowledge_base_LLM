---
tags:
  - Frontend
  - Next.js
  - App Router
  - 文件路由
  - RSC
aliases:
  - Next.js核心
  - App Router
  - 文件系统路由
phase: 3
---

# 01 - Next.js 核心概念与路由

> **学习目标**：理解 Next.js App Router 的文件系统路由、Layout/Page/Loading 约定、Server Components 基础。

> [!info] 🔗 关联知识
> - React 基础 → [[../4.React核心/01-React哲学与JSX|JSX 与组件]]
> - Vue SSR → [[../3.Vue3核心/06-性能优化实战|SSR/SSG/Nuxt]]
> - React Router 对比 → [[../4.React核心/05-React-Router与数据加载|loader/action]]

---

## 一、Next.js 是什么

```
Next.js = React + 文件系统路由 + SSR/SSG/ISR + API Routes + 开箱即用优化

React SPA:         浏览器下载空 HTML → 下载 JS → 渲染
Next.js SSR:       服务端渲染 HTML → 浏览器展示 → hydration 激活
Next.js SSG:       构建时生成 HTML → CDN 分发 → 最快

核心价值：零配置获得 SSR/SSG + 文件路由 + 图片/字体优化 + API 路由
```

---

## 二、App Router 文件系统路由

### 2.1 目录结构

```
app/
├── layout.tsx          → 根布局（所有页面共享）
├── page.tsx            → 首页 /
├── loading.tsx         → 全局 loading
├── error.tsx           → 全局错误边界
├── not-found.tsx       → 404 页面
├── about/
│   └── page.tsx        → /about
├── blog/
│   ├── page.tsx        → /blog
│   ├── [slug]/
│   │   └── page.tsx    → /blog/hello-world（动态路由）
│   └── [...slug]/
│       └── page.tsx    → /blog/a/b/c（捕获所有）
├── (marketing)/        → 路由组（不影响 URL）
│   ├── layout.tsx      → 营销页专用布局
│   ├── pricing/
│   │   └── page.tsx    → /pricing
│   └── features/
│       └── page.tsx    → /features
└── api/
    └── users/
        └── route.ts    → API: /api/users
```

### 2.2 特殊文件约定

| 文件 | 作用 |
|------|------|
| `page.tsx` | 页面组件（必须有才能被访问） |
| `layout.tsx` | 布局（不重新渲染，保留状态） |
| `loading.tsx` | 加载 UI（自动包裹在 Suspense） |
| `error.tsx` | 错误边界 |
| `not-found.tsx` | 404 页面 |
| `template.tsx` | 模板（每次导航都重新渲染） |
| `route.ts` | API 路由 |

### 2.3 Layout

```tsx
// app/layout.tsx — 根布局
export default function RootLayout({ children }: { children: React.ReactNode }) {
    return (
        <html lang="zh-CN">
            <body>
                <Header />
                <main>{children}</main>
                <Footer />
            </body>
        </html>
    )
}

// app/admin/layout.tsx — 嵌套布局
export default function AdminLayout({ children }: { children: React.ReactNode }) {
    return (
        <div className="flex">
            <Sidebar />
            <div className="flex-1">{children}</div>
        </div>
    )
}
```

### 2.4 动态路由

```tsx
// app/blog/[slug]/page.tsx
interface Props {
    params: { slug: string }
}

export default function BlogPost({ params }: Props) {
    return <h1>文章: {params.slug}</h1>
}

// app/shop/[...categories]/page.tsx — 捕获所有
interface Props {
    params: { categories: string[] }
}
// /shop/clothes/shirts → categories = ['clothes', 'shirts']
```

---

## 三、Server Components vs Client Components

```
默认所有组件都是 Server Components（在服务端渲染）

Server Components:                Client Components:
✅ 直接访问数据库/文件系统          ✅ 交互（onClick、useState）
✅ 减少客户端 JS 体积              ✅ 浏览器 API（localStorage）
✅ 安全（密钥不暴露给客户端）        ✅ useEffect、useRef
❌ 不能用 useState/useEffect       ❌ 不能直接访问数据库
❌ 不能用 onClick 等事件            ❌ 增加客户端 JS
```

```tsx
// Server Component（默认）
async function UserList() {
    // 直接在组件中查询数据库！
    const users = await prisma.user.findMany()
    return <ul>{users.map(u => <li key={u.id}>{u.name}</li>)}</ul>
}

// Client Component — 需要 'use client' 指令
'use client'
import { useState } from 'react'

function Counter() {
    const [count, setCount] = useState(0)
    return <button onClick={() => setCount(count + 1)}>{count}</button>
}
```

### 组合模式

```tsx
// ✅ Server Component 包裹 Client Component
async function Dashboard() {
    const data = await fetchDashboardData() // 服务端获取数据
    
    return (
        <div>
            <h1>Dashboard</h1>
            <Stats data={data} />           {/* Server Component */}
            <InteractiveChart data={data} /> {/* Client Component */}
        </div>
    )
}

// ✅ 将数据从 Server 传给 Client
'use client'
function InteractiveChart({ data }: { data: ChartData }) {
    const [zoom, setZoom] = useState(1)
    return <canvas>{/* 用 data 渲染图表 */}</canvas>
}
```

---

## 四、Metadata & SEO

```tsx
// app/page.tsx — 静态 metadata
import type { Metadata } from 'next'

export const metadata: Metadata = {
    title: 'My App',
    description: 'A Next.js application',
    openGraph: {
        title: 'My App',
        description: 'A Next.js application',
        images: ['/og-image.png'],
    },
}

// app/blog/[slug]/page.tsx — 动态 metadata
export async function generateMetadata({ params }: Props): Promise<Metadata> {
    const post = await getPost(params.slug)
    return {
        title: post.title,
        description: post.excerpt,
    }
}
```

---

## 五、Next.js vs Nuxt 3

| | Next.js (React) | Nuxt 3 (Vue) |
|---|----------------|---------------|
| 路由 | 文件系统（app/） | 文件系统（pages/） |
| SSR | App Router + RSC | 内置 SSR |
| 组件 | Server/Client Components | Vue SFC |
| 数据获取 | async Server Components | useAsyncData / useFetch |
| API | Route Handlers | server/api/ |
| 部署 | Vercel / 自托管 | Nitro / 多平台 |

---

## 六、常见面试题

### Q1: App Router 和 Pages Router 的区别？

App Router（Next.js 13+）使用 React Server Components，支持嵌套 layout、streaming、更细粒度的数据获取。Pages Router 是旧模式，使用 getServerSideProps/getStaticProps。

### Q2: Server Component 的好处？

减少客户端 JS 体积（组件代码不发送到浏览器）、直接访问后端资源、自动代码分割。

---

## 导航

➡️ [[02-渲染策略(SSR-SSG-ISR)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
