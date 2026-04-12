---
tags:
  - Frontend
  - MOC
  - 知识图谱
  - index
aliases:
  - 前端知识图谱
  - Frontend MOC
---

# 前端知识图谱 (MOC)

> 前端学习的中枢导航。所有笔记的概念关联、学习路径和跨领域桥接都在这里。

---

## 学习路线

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

## Phase 0：Web 底座

| 笔记 | 核心概念 |
|------|---------|
| [[01-HTML语义化与DOM树]] | 语义标签、DOM 树结构、SEO |
| [[02-CSS盒模型与Flex网格布局]] | 盒模型、Flex/Grid、选择器、单位、动画 |
| [[03-TailwindCSS快速入门]] | Utility-first、响应式前缀、暗色模式 |
| [[04-JS基础语法与异步请求]] | let/const、箭头函数、DOM 操作、Fetch |
| [[05-JS核心语法补全]] | 数组方法、解构、展开、模块系统、this |
| [[06-浏览器渲染原理]] | 渲染流水线、关键渲染路径、性能优化 |
| [[07-Web Storage与浏览器API]] | localStorage/Cookie/IndexedDB、Web Worker、Observer API |
| [[08-错误处理与调试技巧]] | Error 类型、全局错误捕获、Chrome DevTools、Source Map |

## Phase 1：JavaScript 进阶 + TypeScript

| 笔记 | 核心概念 |
|------|---------|
| [[01-闭包与作用域链]] | 执行上下文、词法作用域、闭包应用（防抖）|
| [[02-原型链与ES6类]] | 原型链查找、class 语法糖、继承 |
| [[03-事件循环(EventLoop)与异步]] | 宏任务/微任务、单线程模型、async/await |
| [[04-Promise深入与异步模式]] | Promise 静态方法、并发控制、错误传播、手写 Promise |
| [[05-Proxy与Reflect元编程]] | Proxy 13 种拦截器、Reflect、Vue 3 响应式基石 |
| [[06-JS设计模式精选]] | 单例、观察者、发布订阅、策略、代理、装饰器 |
| [[01-基础类型与接口]] | TS 类型、泛型、类型收窄、条件类型、映射类型 |
| [[02-泛型与高级类型]] | 泛型约束、交叉类型、索引类型、条件类型分发、infer |
| [[03-类型体操与实战技巧]] | 递归类型、状态机类型、tsconfig、声明文件 |

## Phase 2：Vue 3 核心

| 笔记 | 核心概念 |
|------|---------|
| [[01-响应式原理(Proxy)]] | Proxy 代理、依赖收集、派发更新 |
| [[02-虚拟DOM与Diff算法]] | VNode 结构、Diff 策略、性能优化 |
| [[03-组件化思想与组合式API]] | Setup、ref/reactive、生命周期钩子 |
| [[04-组件通信与Pinia状态管理]] | Props/Emit、Provide/Inject、Pinia |
| [[05-Vue-Router路由体系]] | 动态路由、导航守卫、路由懒加载 |
| [[06-Slot插槽与高级组件模式]] | 默认/具名/作用域插槽、组件 v-model |
| [[07-性能优化实战]] | 懒加载、代码分割、Tree Shaking |

## Phase 3：工程化与 AI 前端

| 笔记 | 核心概念 |
|------|---------|
| [[01-Vite原理与构建优化]] | ESBuild、HMR、代码分割 |
| [[02-前端流式请求(SSE)]] | EventSource、流式渲染、打字机效果 |

---

## 🔗 概念贯穿线

### 1. 语言演进线
```
JS 基础语法 → 闭包/原型链 → TypeScript → Vue 组合式 API
```
### 2. 渲染链路线
```
HTML DOM 树 → CSS 盒模型/布局 → [[06-浏览器渲染原理|浏览器渲染]] → 虚拟 DOM → [[3.Vue3核心/02-虚拟DOM与Diff算法|Diff算法]] → [[3.Vue3核心/07-性能优化实战|性能优化]]
```
### 3. 状态管理线
```
变量/闭包 → Vue Proxy 响应式 → Pinia 集中状态 → 跨组件通信
```
### 4. 全栈桥接线（与 Go 后端联动）
```
Fetch/async-await ←→ Go RESTful API（[[02-RESTful-API设计]]）
CORS 中间件      ←→ Go 中间件模式（[[03-中间件模式]]）
JWT 认证前端存储  ←→ Go JWT 签发（[[05-认证与安全]]）
```

---

## 🏠 全局导航

- [[Golang README|Go 学习路线图]]
- [[MOC-Go知识图谱|Go 知识图谱]]
