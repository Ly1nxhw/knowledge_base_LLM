---
tags:
  - Frontend
  - Node.js
  - V8
  - 模块系统
  - npm
aliases:
  - Node.js运行时
  - CommonJS
  - ESM
  - npm/pnpm
phase: 3
---

# 01 - Node.js 运行时与模块系统

> **学习目标**：理解 Node.js 运行时架构、V8 引擎、CommonJS 与 ESM 模块系统、npm/pnpm 包管理。

> [!info] 🔗 关联知识
> - JS 事件循环 → [[../1.JavaScript进阶/03-事件循环(EventLoop)与异步|Node.js Event Loop]]
> - ES Modules → [[../0.Web基础/05-JS核心语法补全|import/export]]
> - Go 运行时对比 → Go runtime（GC、goroutine 调度器）

---

## 一、Node.js 架构

```
┌───────────────────────────────────┐
│           Node.js API             │  ← fs, http, path, crypto...
├───────────────────────────────────┤
│        Node.js Bindings (C++)     │  ← JS 与 C++ 的桥梁
├──────────────┬────────────────────┤
│    V8 引擎    │     libuv          │
│  (JS 编译执行) │  (异步 I/O 事件循环)  │
├──────────────┴────────────────────┤
│         操作系统（Linux/macOS/Win） │
└───────────────────────────────────┘
```

| 组件 | 作用 |
|------|------|
| **V8** | Google 的 JS 引擎，将 JS 编译为机器码 |
| **libuv** | 跨平台异步 I/O 库，提供事件循环、线程池 |
| **Node API** | 内置模块（fs/http/path/crypto/stream 等） |

### 与 Go 运行时对比

| | Node.js | Go |
|---|--------|-----|
| 运行时 | V8 + libuv | Go runtime |
| 并发模型 | 单线程 + 事件循环 | 多线程 + goroutine |
| I/O | 异步非阻塞（回调/Promise） | 同步风格（runtime 自动调度） |
| GC | V8 分代 GC | 三色标记 + 并发 GC |

---

## 二、模块系统

### 2.1 CommonJS (CJS)

```javascript
// math.js — 导出
module.exports = {
    add: (a, b) => a + b,
    multiply: (a, b) => a * b,
}

// 或具名导出
exports.add = (a, b) => a + b

// app.js — 导入
const { add, multiply } = require('./math')
```

### 2.2 ES Modules (ESM)

```javascript
// math.mjs（或 package.json 中 "type": "module"）
export function add(a, b) { return a + b }
export function multiply(a, b) { return a * b }
export default class Calculator { /* ... */ }

// app.mjs
import Calculator, { add, multiply } from './math.mjs'
```

### 2.3 CJS vs ESM 对比

| | CommonJS | ES Modules |
|---|---------|-----------|
| 语法 | `require()` / `module.exports` | `import` / `export` |
| 加载 | 运行时同步加载 | 编译时静态分析 |
| 顶层 await | ❌ | ✅ |
| Tree Shaking | ❌（动态 require 无法分析） | ✅（静态导入可分析） |
| 文件后缀 | `.js`（默认 CJS） | `.mjs` 或 `"type": "module"` |
| 循环依赖 | 返回部分导出 | 实时绑定（live binding） |
| 趋势 | 遗留 | **标准，推荐** |

### 2.4 package.json 关键字段

```jsonc
{
    "name": "my-app",
    "version": "1.0.0",
    "type": "module",           // 启用 ESM（否则默认 CJS）
    "main": "./dist/index.cjs", // CJS 入口
    "module": "./dist/index.mjs",// ESM 入口
    "types": "./dist/index.d.ts",// TS 类型入口
    "exports": {                 // 条件导出（现代推荐）
        ".": {
            "import": "./dist/index.mjs",
            "require": "./dist/index.cjs",
            "types": "./dist/index.d.ts"
        },
        "./utils": {
            "import": "./dist/utils.mjs"
        }
    },
    "engines": { "node": ">=18" },
    "scripts": {
        "dev": "tsx watch src/index.ts",
        "build": "tsup src/index.ts",
        "start": "node dist/index.mjs"
    }
}
```

---

## 三、包管理器

### npm vs pnpm vs yarn

| | npm | pnpm | yarn |
|---|-----|------|------|
| 安装速度 | 慢 | **最快** | 快 |
| 磁盘占用 | 大（每项目复制） | **最小**（硬链接） | 中等 |
| 幽灵依赖 | ⚠️ 存在 | ❌ 严格隔离 | ⚠️ 存在 |
| monorepo | workspaces | **workspace 最成熟** | workspaces |
| Lock 文件 | package-lock.json | pnpm-lock.yaml | yarn.lock |

```bash
# pnpm 推荐用法
pnpm install                 # 安装依赖
pnpm add express             # 添加生产依赖
pnpm add -D typescript       # 添加开发依赖
pnpm run dev                 # 执行脚本
pnpm dlx create-next-app     # 临时执行（等价 npx）
```

### 幽灵依赖问题

```
npm/yarn 的 node_modules 是扁平化的：
  node_modules/
    express/
    body-parser/     ← express 的依赖，但你也能 import 它
    
pnpm 使用符号链接，只暴露你明确安装的包：
  node_modules/
    .pnpm/           ← 真实文件在这里
    express -> .pnpm/express/
    // body-parser 在这里找不到 ← 幽灵依赖被消除
```

---

## 四、Node.js 内置模块精选

```typescript
import fs from 'node:fs/promises'
import path from 'node:path'
import { createServer } from 'node:http'
import { EventEmitter } from 'node:events'

// 文件操作
const content = await fs.readFile('./data.json', 'utf-8')
await fs.writeFile('./output.txt', 'Hello Node.js')
const files = await fs.readdir('./src')

// 路径处理
path.join(__dirname, 'src', 'index.ts')  // 拼接路径
path.resolve('./src')                     // 绝对路径
path.extname('file.ts')                  // '.ts'
path.basename('/a/b/file.ts', '.ts')     // 'file'

// HTTP 服务器
const server = createServer((req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ message: 'Hello' }))
})
server.listen(3000)
```

---

## 五、常见面试题

### Q1: Node.js 是单线程的吗？

主线程（V8 执行 JS）是单线程的，但 libuv 有线程池（默认 4 个）处理文件 I/O、DNS 查询等。网络 I/O 使用 epoll/kqueue 等系统调用，不占线程。

### Q2: require 和 import 能混用吗？

ESM 中可以 `import` CJS 模块（默认导出），但 CJS 中不能 `require` ESM 模块（需要用 `import()`动态导入）。

### Q3: package.json 中 dependencies 和 devDependencies 的区别？

- `dependencies`：运行时需要的包（express、prisma）
- `devDependencies`：只在开发/构建时需要（typescript、vitest、eslint）
- 部署时 `npm install --production` 只安装 dependencies

---

## 导航

➡️ [[02-Express与Koa框架]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
