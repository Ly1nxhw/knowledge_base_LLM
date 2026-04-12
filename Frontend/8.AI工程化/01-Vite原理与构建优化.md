---
tags:
  - Frontend
  - Vite
  - ESBuild
  - Rollup
  - 构建工具
aliases:
  - Vite原理
  - ESBuild
  - HMR
  - Vite插件
phase: 5
---

# 01 - Vite 原理与构建优化

> **学习目标**：深入理解 Vite 的开发/构建双引擎架构、HMR 原理、插件开发，以及与 Webpack 的对比。

> [!info] 🔗 关联知识
> - Vue 性能优化 → [[../3.Vue3核心/06-性能优化实战|Vite 构建配置]]
> - ES Modules → [[../5.Node.js与服务端/01-Node.js运行时与模块系统|ESM]]
> - TS 工程化 → [[../2.TypeScript/04-TS工程化配置|tsconfig]]

---

## 一、Vite 架构

```
开发环境:                          生产构建:
┌────────────┐                    ┌────────────┐
│  ESBuild    │ ← 预构建依赖       │  Rollup    │ ← 打包
│  (Go 编写)  │   (node_modules)  │  (JS 编写)  │   (Tree Shaking)
├────────────┤                    ├────────────┤
│  原生 ESM   │ ← 按需加载源码     │  代码分割    │ ← chunk 拆分
│  浏览器请求  │   (不打包！)       │  压缩/混淆   │   (terser/esbuild)
└────────────┘                    └────────────┘
  启动: <500ms                      输出: dist/
```

### 为什么 Vite 开发快？

| | Webpack | Vite |
|---|--------|------|
| 启动 | 打包所有模块 → 启动（慢） | 启动 → 按需编译（快） |
| HMR | 重新打包变化的 chunk | 只更新变化的模块 |
| 依赖处理 | 每次都打包 | ESBuild 预构建一次 |
| 文件处理 | Loader 链（JS 编写） | ESBuild（Go 编写，10-100x 快） |

---

## 二、预构建 (Pre-bundling)

```typescript
// vite.config.ts
export default defineConfig({
    optimizeDeps: {
        // 预构建的依赖（ESBuild 处理）
        include: [
            'vue',
            'vue-router',
            'pinia',
            'axios',
            'lodash-es',
        ],
        // 排除不需要预构建的
        exclude: ['@vueuse/core'],
    },
})
```

```
预构建做了什么？
1. CJS → ESM 转换（node_modules 里很多还是 CJS）
2. 合并小模块（lodash-es 有 600+ 个文件，合并为 1 个）
3. 缓存到 node_modules/.vite/

结果：浏览器一次 import 加载一个文件，而不是 600 个请求
```

---

## 三、HMR 原理

```
1. 文件变更 → Vite 检测到
2. 分析变更影响范围（模块图）
3. 通过 WebSocket 通知浏览器
4. 浏览器只重新请求变化的模块
5. 执行热更新回调（Vue SFC 自动支持）
```

```typescript
// 手动 HMR API（插件/库开发时用）
if (import.meta.hot) {
    import.meta.hot.accept('./module.ts', (newModule) => {
        // 模块更新时的回调
        console.log('Module updated:', newModule)
    })
    
    import.meta.hot.dispose(() => {
        // 清理旧模块的副作用
    })
}
```

---

## 四、Vite 插件

### 4.1 插件 API

```typescript
// vite-plugin-example.ts
import type { Plugin } from 'vite'

export function myPlugin(): Plugin {
    return {
        name: 'vite-plugin-my',
        
        // 配置阶段
        config(config, { command }) {
            if (command === 'build') {
                // 修改构建配置
            }
        },
        
        // 解析模块 ID
        resolveId(source) {
            if (source === 'virtual:my-module') {
                return '\0virtual:my-module'
            }
        },
        
        // 加载模块内容
        load(id) {
            if (id === '\0virtual:my-module') {
                return `export const time = ${Date.now()}`
            }
        },
        
        // 转换代码
        transform(code, id) {
            if (id.endsWith('.md')) {
                const html = markdownToHtml(code)
                return `export default ${JSON.stringify(html)}`
            }
        },
        
        // 开发服务器中间件
        configureServer(server) {
            server.middlewares.use('/api/health', (req, res) => {
                res.end(JSON.stringify({ status: 'ok' }))
            })
        },
    }
}
```

### 4.2 常用插件

```typescript
// vite.config.ts
import vue from '@vitejs/plugin-vue'
import { visualizer } from 'rollup-plugin-visualizer'
import compression from 'vite-plugin-compression'
import Components from 'unplugin-vue-components/vite'
import AutoImport from 'unplugin-auto-import/vite'

export default defineConfig({
    plugins: [
        vue(),
        
        // 自动导入组件
        Components({ dts: true }),
        
        // 自动导入 API（ref/computed/watch...）
        AutoImport({
            imports: ['vue', 'vue-router', 'pinia'],
            dts: true,
        }),
        
        // Gzip/Brotli 压缩
        compression({ algorithm: 'brotliCompress' }),
        
        // Bundle 分析
        visualizer({ open: true, gzipSize: true }),
    ],
})
```

---

## 五、生产构建优化

```typescript
export default defineConfig({
    build: {
        target: 'es2022',
        
        // 代码分割
        rollupOptions: {
            output: {
                manualChunks: {
                    'vue-vendor': ['vue', 'vue-router', 'pinia'],
                    'ui-vendor': ['element-plus', '@vueuse/core'],
                    'chart-vendor': ['echarts'],
                },
            },
        },
        
        // 压缩
        minify: 'esbuild',      // 或 'terser'（更小但更慢）
        
        // 分析
        reportCompressedSize: true,
        
        // chunk 大小警告
        chunkSizeWarningLimit: 500, // KB
        
        // CSS 代码分割
        cssCodeSplit: true,
    },
})
```

### 环境变量

```bash
# .env.production
VITE_API_URL=https://api.example.com
VITE_APP_TITLE=My App

# .env.development
VITE_API_URL=http://localhost:3000
VITE_APP_TITLE=My App (Dev)
```

```typescript
// 使用
const apiUrl = import.meta.env.VITE_API_URL
const isDev = import.meta.env.DEV
const isProd = import.meta.env.PROD
```

---

## 六、Vite vs Webpack

| | Vite | Webpack |
|---|------|---------|
| 开发启动 | <500ms | 10-60s |
| HMR 速度 | <50ms | 1-10s |
| 构建速度 | 快（Rollup + ESBuild） | 中等 |
| 配置量 | 极少 | 大量 |
| 生态 | 快速增长 | 最大 |
| 适用 | 新项目（推荐） | 旧项目/复杂配置 |

---

## 七、常见面试题

### Q1: Vite 为什么开发环境不打包？

利用浏览器原生 ESM 支持，每个模块是独立的 HTTP 请求。修改一个文件只需重新编译该文件，不需要重新打包整个应用。

### Q2: ESBuild 为什么快？

1. Go 编写（编译型语言，比 JS 快 10-100x）
2. 充分利用多核 CPU（并行处理）
3. 没有 AST → 代码 → AST 的多次转换

### Q3: 为什么生产环境用 Rollup 而不是 ESBuild？

ESBuild 的代码分割和 CSS 处理还不够成熟。Rollup 有更好的 Tree Shaking、更灵活的代码分割、更成熟的插件生态。

---

## 导航

➡️ [[02-前端流式请求(SSE)]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
