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
| 01 | [[01-HTML语义化与DOM树]] | 语义标签、DOM 树、SEO、ARIA、表单高级用法 |
| 02 | [[02-CSS盒模型与Flex网格布局]] | 盒模型、Flex/Grid、CSS 变量、BFC、媒体查询 |
| 03 | [[03-TailwindCSS快速入门]] | Utility-first、JIT、@apply、插件机制 |
| 04 | [[04-JS基础语法与异步请求]] | 数据类型、类型转换、DOM 操作、Fetch、正则 |
| 05 | [[05-JS核心语法补全]] | 数组方法、ES Modules、WeakMap、迭代器/生成器 |
| 06 | [[06-浏览器渲染原理]] | 渲染流水线、Web Vitals、Lighthouse、Service Worker |
| 07 | [[07-Web Storage与浏览器API]] | localStorage/Cookie/IndexedDB、Web Worker、Observer |
| 08 | [[08-错误处理与调试技巧]] | Error 类型、DevTools、Source Map、全局错误捕获 |

**🛠️ 项目**: Tailwind Landing Page → `projects/tailwind-landing-page/`

---

## 🏗️ Phase 1 — JavaScript 进阶 + TypeScript

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-闭包与作用域链]] | 闭包、防抖/节流、柯里化、偏函数、手写 bind |
| 02 | [[02-原型链与ES6类]] | 原型链、私有字段 #、Mixin、手写 new/instanceof |
| 03 | [[03-事件循环(EventLoop)与异步]] | 宏/微任务、Node.js 事件循环、async 演进历程 |
| 04 | [[04-Promise深入与异步模式]] | Promise 静态方法、并发控制、手写 Promise |
| 05 | [[05-Proxy与Reflect元编程]] | 13 种拦截器、Reflect、Vue 3 响应式基石 |
| 06 | [[06-JS设计模式精选]] | 单例、观察者、发布订阅、策略、代理、装饰器 |
| 07 | [[01-基础类型与接口]] | TS 类型、泛型、映射类型、模板字面量类型 |
| 08 | [[02-泛型与高级类型]] | 泛型约束、交叉类型、索引类型、条件类型分发、infer |
| 09 | [[03-类型体操与实战技巧]] | 递归类型、状态机类型、tsconfig、声明文件 |

---

## 🚀 Phase 2 — Vue 3 核心

| # | 笔记 | 核心概念 |
|---|------|---------|
| 01 | [[01-响应式原理(Proxy)]] | Proxy、effectScope、shallowRef、toRefs/toRaw |
| 02 | [[02-虚拟DOM与Diff算法]] | VNode、PatchFlag、Block Tree、Vue vs React Diff |
| 03 | [[02-组件化思想与组合式API]] | defineModel、defineExpose、Composable 最佳实践 |
| 04 | [[03-组件通信与Pinia状态管理]] | Props/Emit、Pinia 插件系统、Store 互调 |
| 05 | [[04-Vue-Router路由体系]] | addRoute 权限路由、滚动行为、路由过渡动画 |
| 06 | [[05-Slot插槽与高级组件模式]] | Teleport、Suspense、递归组件 |
| 07 | [[06-性能优化实战]] | SSR/SSG、Vite 构建优化、v-memo |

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
