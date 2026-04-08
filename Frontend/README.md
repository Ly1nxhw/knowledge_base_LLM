---
tags:
  - Frontend
  - MOC
  - 学习路线
  - index
aliases:
  - 前端学习路线图
  - Frontend 导航
  - Frontend README
---

# 前端学习路线图

> **目标**：从零基础到能独立开发生产级 Vue 3 应用，最终与 Go 后端打通全栈。

## 学习路线总览

```
Phase 0              Phase 1              Phase 2             Phase 3
Web 底座              JS 原理 + TS          Vue 3 体系           AI 工程化
┌────────────┐      ┌────────────┐      ┌────────────┐      ┌────────────┐
│ HTML/CSS   │ ──▶  │ 闭包/原型链  │ ──▶  │ 响应式/组件  │ ──▶  │ Vite/SSE   │
│ Tailwind   │      │ EventLoop  │      │ Pinia/Router│      │ AI Chat UI │
│ JS 基础     │      │ TypeScript │      │ Dashboard   │      │            │
└────────────┘      └────────────┘      └────────────┘      └────────────┘
```

---

## 🐣 Phase 0 — Web 底座

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-HTML语义化与DOM树]] | 语义标签、DOM 树结构、SEO |
| 02 | [[02-CSS盒模型与Flex网格布局]] | 盒模型四层、Flex 弹性布局、定位 |
| 03 | [[03-TailwindCSS快速入门]] | Utility-first、响应式前缀、暗色模式 |
| 04 | [[04-JS基础语法与异步请求]] | let/const、箭头函数、DOM 操作、Fetch |

**🛠️ 项目**: Tailwind Landing Page → `projects/tailwind-landing-page/`

---

## 🏗️ Phase 1 — JavaScript 进阶 + TypeScript

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-闭包与作用域链]] | 执行上下文、词法作用域、防抖/节流 |
| 02 | [[02-原型链与ES6类]] | 原型链查找、class 语法糖、继承 |
| 03 | [[03-事件循环(EventLoop)与异步]] | 宏/微任务、Event Loop、async/await 本质 |
| 04 | [[01-基础类型与接口]] | TS 类型、Interface、泛型、Utility Types |

---

## 🚀 Phase 2 — Vue 3 核心

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-响应式原理(Proxy)]] | Proxy 代理、依赖收集/派发更新、ref vs reactive |
| 02 | [[02-组件化思想与组合式API]] | `<script setup>`、computed/watch、Composables |
| 03 | [[03-组件通信与Pinia状态管理]] | Props/Emit/Provide/Inject、Pinia Store |
| 04 | [[04-Vue-Router路由体系]] | SPA 路由、导航守卫、懒加载 |

**🛠️ 项目**: Vue Dashboard → `projects/dashboard-app/`

---

## ⚡ Phase 3 — AI 工程化

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-Vite原理与构建优化]] | ESBuild、HMR、代码分割 |
| 02 | [[02-前端流式请求(SSE)]] | EventSource、流式渲染、打字机效果 |

**🛠️ 项目**: AI Chat Web → `projects/ai-chat-web/`

---

## 当前进度

- [x] Phase 0：Web 底座 ✅
- [x] Phase 1：JS 进阶 + TypeScript ✅
- [x] Phase 2：Vue 3 核心（理论）✅
- [ ] Phase 2：Vue Dashboard 实战
- [ ] Phase 3：AI 工程化

---

## 🔗 全栈桥接（与 Go 后端关联）

| 前端概念 | Go 后端对照 |
|---------|------------|
| Fetch/async-await | [[02-RESTful-API设计\|Go HTTP API]] |
| 导航守卫 | [[03-中间件模式\|Go 中间件]] |
| JWT 前端存储 | [[05-认证与安全\|Go JWT 签发]] |
| SSE 流式请求 | [[03-消息队列\|Go 消息推送]] |
