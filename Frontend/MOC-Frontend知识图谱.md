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
Phase 0         Phase 1          Phase 2          Phase 3           Phase 4          Phase 5
Web 底座         JS原理+TS         框架体系          Node.js全栈        跨端与桌面        AI工程化
┌──────────┐  ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│ HTML/CSS │→│ 闭包/原型链 │→│ Vue3 体系  │→│ Node.js  │→│ Electron │→ │ Vite/构建 │
│ Tailwind │  │ EventLoop│   │ React 体系 │   │ Express  │   │ Tauri    │   │ SSE/流式  │
│ JS 基础   │  │ TS 完整   │   │ 状态管理   │   │ Next.js  │   │ React    │   │ AI Chat  │
│ 浏览器原理 │  │ 设计模式  │   │ 路由/测试  │   │ 数据库    │   │ Native   │   │ Agent UI │
└──────────┘  └──────────┘   └──────────┘   └──────────┘   └──────────┘   └──────────┘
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
| [[04-TS工程化配置]] | tsconfig 详解、monorepo、ESLint + Prettier |
| [[05-TS与框架集成]] | Vue3+TS、React+TS、泛型组件、类型安全 API |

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
| [[07-Composables模式与最佳实践]] | Composable 设计、VueUse、Mixin 对比 |
| [[08-Vue单元测试(Vitest)]] | Vitest、组件测试、Pinia 测试、快照测试 |

## Phase 2b：React 核心

| 笔记 | 核心概念 |
|------|--------|
| [[01-React哲学与JSX]] | UI=f(state)、JSX 语法、组件思维、Vue 对比 |
| [[02-Hooks核心(useState-useEffect)]] | useState、useEffect、闭包陷阱、依赖数组 |
| [[03-高级Hooks与自定义Hook]] | useRef、useMemo、useCallback、useContext |
| [[04-React状态管理]] | Zustand、Redux Toolkit、Context、Pinia 对比 |
| [[05-React-Router与数据加载]] | React Router v6、嵌套路由、loader/action |
| [[06-React性能优化与测试]] | React.memo、Suspense、并发特性、Testing Library |

## Phase 3：Node.js 与服务端

| 笔记 | 核心概念 |
|------|--------|
| [[01-Node.js运行时与模块系统]] | V8、libuv、CJS vs ESM、npm/pnpm |
| [[02-Express与Koa框架]] | 中间件模型、路由、错误处理、Go Gin 对比 |
| [[03-数据库操作(Prisma-Drizzle)]] | Prisma schema、Drizzle、Go GORM 对比 |
| [[04-认证与安全(JWT-OAuth)]] | JWT、OAuth2.0、Token 刷新、安全防护 |
| [[05-REST与GraphQL-API设计]] | RESTful、GraphQL、tRPC、Zod 验证 |
| [[06-Node.js性能与部署]] | Cluster、PM2、Docker、Go 部署对比 |

## Phase 3b：Next.js 全栈

| 笔记 | 核心概念 |
|------|--------|
| [[01-Next.js核心概念与路由]] | App Router、文件路由、Server Components |
| [[02-渲染策略(SSR-SSG-ISR)]] | SSR/SSG/ISR、Streaming、Hydration |
| [[03-数据获取与Server-Actions]] | fetch 缓存、Server Actions、revalidate |
| [[04-中间件与认证]] | Middleware、NextAuth、路由保护 |
| [[05-部署与性能优化]] | Vercel、Edge Runtime、Image/Font 优化 |

## Phase 4：跨端开发

| 笔记 | 核心概念 |
|------|--------|
| [[01-Electron基础架构]] | 主/渲染进程、IPC、BrowserWindow、安全 |
| [[02-Electron实战与打包]] | electron-builder、自动更新、系统托盘 |
| [[03-Tauri入门(Rust替代方案)]] | Tauri vs Electron、Rust 命令、权限系统 |
| [[04-React-Native与移动端概览]] | RN 核心组件、Expo、Flutter 对比 |

## Phase 5：AI 工程化

| 笔记 | 核心概念 |
|------|--------|
| [[01-Vite原理与构建优化]] | ESBuild/Rollup、HMR、插件开发、Webpack 对比 |
| [[02-前端流式请求(SSE)]] | SSE、fetch streaming、Vue/React 封装 |
| [[03-AI-Chat-UI实战]] | 流式打字机、Markdown 渲染、代码高亮 |
| [[04-前端调用LLM-API模式]] | OpenAI SDK、Function Calling、Agent UI |

---

## 🔗 概念贯穿线

### 1. 语言演进线
```
JS 基础语法 → 闭包/原型链 → TypeScript → Vue/React 组件化
```
### 2. 渲染链路线
```
HTML DOM → CSS 布局 → 浏览器渲染 → 虚拟 DOM → Diff → SSR/SSG → 性能优化
```
### 3. 状态管理线
```
var/闭包 → Vue Proxy → Pinia | React useState → Zustand/Redux → 跨组件通信
```
### 4. 全栈线
```
前端 Fetch → Node.js Express/Koa → Prisma/DB → Next.js 全栈 → 部署
```
### 5. AI 工程化线
```
Vite 构建 → SSE 流式请求 → Chat UI → OpenAI SDK → Function Calling → Agent
```
### 6. 跨端线
```
React/Vue Web → Electron 桌面 → Tauri → React Native 移动端
```
### 7. Go 桥接线
```
Fetch/async-await ←→ Go RESTful API
Express 中间件    ←→ Go Gin 中间件
JWT 前端存储      ←→ Go JWT 签发
Node.js 部署      ←→ Go Docker 部署
```

---

## 🏠 全局导航

- [[Golang README|Go 学习路线图]]
- [[MOC-Go知识图谱|Go 知识图谱]]
