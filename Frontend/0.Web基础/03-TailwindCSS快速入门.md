---
tags:
  - Frontend
  - Web基础
  - Tailwind
  - CSS框架
aliases:
  - TailwindCSS快速入门
  - Tailwind CSS
  - Tailwind 基础
phase: 0
---

# 03 - Tailwind CSS 快速入门

> **学习目标**：理解工具类优先（Utility-first）的编写思路，掌握前端最高效的“行内写样式”开发范式。

> [!info] 🔗 关联知识
> - 基础概念映射 → [[02-CSS盒模型与Flex网格布局]]
> - 响应式配置 → [[../3.Vue3核心/01-Vite原理与构建优化|Vite构建优化]]
> - 组件封装 → [[../3.Vue3核心/02-虚拟DOM与Diff算法|Vue3组件]]

---

## 一、为什么会有 Tailwind?

原来写 CSS：
```html
<div class="chat-notification">
  <div class="chat-notification-logo-wrapper">
    <img class="chat-notification-logo" src="/img/logo.svg" alt="ChitChat Logo">
  </div>
  <div class="chat-notification-content">
    <h4 class="chat-notification-title">ChitChat</h4>
    <p class="chat-notification-message">You have a new message!</p>
  </div>
</div>
<!-- 然后去另一个文件里写 50 行 CSS 给上面的人起名字，再排版 -->
```
痛点：起名字太难 ("语义化类名" 让人绝望)、文件来回跳、CSS 体积越来越大只增不减。

**Tailwind CSS 的思维方式**：不用起名字了！直接把所有的微小 CSS 属性变成类名，填进 HTML。

使用 Tailwind：
```html
<div class="p-6 max-w-sm mx-auto bg-white rounded-xl shadow-lg flex items-center gap-x-4">
  <div class="shrink-0">
    <img class="h-12 w-12" src="/img/logo.svg" alt="ChitChat Logo">
  </div>
  <div>
    <div class="text-xl font-medium text-black">ChitChat</div>
    <p class="text-slate-500">You have a new message!</p>
  </div>
</div>
```

---

## 二、Tailwind 核心类名速查映射表

只要你懂得上一节的 CSS 原理，Tailwind 类名几乎可以直接靠猜。数字通常代表一种缩放比例（1 = 0.25rem = 4px）。

### 2.1 盒子模型 (Margin, Padding, Sizes)
- `m-4` = margin: 16px
- `mt-4` = margin-top: 16px (`mb`, `ml`, `mr`, `mx` 左右, `my` 上下)
- `p-4` = padding: 16px (内边距同理 `px`, `py`)
- `w-full` = width: 100%
- `h-screen` = height: 100vh (视口高度)
- `max-w-7xl` = max-width: 1280px

### 2.2 布局与 Flex (Layout)
- `flex` = display: flex
- `flex-col` = flex-direction: column (纵向排)
- `justify-between` = justify-content: space-between
- `items-center` = align-items: center (垂直居中)
- `gap-4` = gap: 16px (孩子间的间隙)
- `hidden` = display: none

### 2.3 颜色与字体 (Colors & Typography)
颜色格式均为 `分类-色系-深浅度` (50最淡, 900最深)。
- `text-blue-500` = 字体蓝色
- `bg-slate-900` = 背景深灰色
- `border-gray-200` = 浅灰色边框 (前提需要加类名 `border` 激活用)
- `text-sm`, `text-lg`, `text-2xl` = 字号大小
- `font-bold` = 粗体

### 2.4 圆角与阴影 (Borders & Shadows)
- `rounded-lg` = 偏圆的倒角
- `rounded-full` = 彻底的胶囊形/圆脸
- `shadow-md` = 中级阴影 (极其优雅的阴影预设)
- `ring-2` = 外围光闪/边框包围感

---

## 三、Tailwind 进阶机制：状态与响应式修饰符

这才是 Tailwind 的大杀器：用前缀解决交互和手机适配。

### 3.1 悬停/点击交互 (Hover/Active)
```html
<button class="bg-blue-500 hover:bg-blue-700 active:bg-blue-800 text-white ...">
  保存
</button>
<!-- 重点关注：hover: 和 active: 修饰符 -->
```

### 3.2 黑暗模式 (Dark Mode)
```html
<!-- 这个框平时是白色，激活暗色模式时自动变成深灰 -->
<div class="bg-white dark:bg-slate-800 text-black dark:text-white">
  我的卡片
</div>
```

### 3.3 响应式设计 (Responsive)
Tailwind 采用 **移动端优先 (Mobile-First)** 原则。
直接写的类（无前缀），默认是手机端生效。
`md:` 起效于平板，`lg:` 起效于桌面。

```html
<!-- 手机上纵向排 (flex-col)，屏幕到了 md (768px) 及以上，就变成横向排 (flex-row) -->
<div class="flex flex-col md:flex-row">
  <div>左边</div>
  <div>右边</div>
</div>

<!-- 手机上是红色字体，到了平板就变成绿色！ -->
<p class="text-red-500 md:text-green-500">可变色的神奇文字</p>
```

---

## 四、常见的反模式，不要这么做 ❌

1. **强行在 HTML 拼装超长类名做动画**
   复杂的帧动画（Keyframes）还是建议在 `.css` 给定特定的类，或者提取到 `@layer` 中。
   
2. **"类名灾难" 不提取组件**
   如果你发现有 10 个按钮长一样，每个都要写 14 个 tailwind 类名，你觉得好烦？
   在 Vue 框架中，我们**不在** CSS 里做 `@apply` 提取（那样破坏了 Tailwind 的原子理念），而是**直接把他封装为 Vue 组件 `<BaseButton>`**，复用组件而不是复用 CSS。

---

## 五、tailwind.config.js 自定义配置

```javascript
// tailwind.config.js
/** @type {import('tailwindcss').Config} */
export default {
    content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
    darkMode: 'class',  // 'class' 手动控制 | 'media' 跟随系统
    theme: {
        extend: {
            // 扩展颜色（不覆盖默认色板）
            colors: {
                brand: {
                    50:  '#eff6ff',
                    500: '#3b82f6',
                    900: '#1e3a5f',
                },
            },
            // 扩展字体
            fontFamily: {
                sans: ['Inter', 'system-ui', 'sans-serif'],
                mono: ['JetBrains Mono', 'monospace'],
            },
            // 扩展断点
            screens: {
                '3xl': '1920px',
            },
            // 扩展动画
            animation: {
                'fade-in': 'fadeIn 0.3s ease-in-out',
            },
            keyframes: {
                fadeIn: {
                    '0%': { opacity: '0' },
                    '100%': { opacity: '1' },
                },
            },
        },
    },
    plugins: [
        require('@tailwindcss/typography'),  // prose 排版类
        require('@tailwindcss/forms'),       // 表单美化
    ],
}
```

> 使用 `extend` 而非直接在 `theme` 下写，可以保留 Tailwind 默认色板而不是覆盖它。

---

## 六、@apply 指令与何时使用

```css
/* src/styles/components.css */
@layer components {
    /* 当一组类名在多个非组件的 HTML 元素中重复出现时使用 */
    .btn-primary {
        @apply rounded-lg bg-blue-500 px-4 py-2 text-white font-medium
               hover:bg-blue-600 active:bg-blue-700
               transition-colors duration-150;
    }
    
    .input-field {
        @apply rounded-lg border border-slate-300 bg-white px-3 py-2
               text-slate-900 placeholder:text-slate-400
               focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20
               dark:border-slate-600 dark:bg-slate-800 dark:text-white;
    }
}
```

**何时用 @apply？**
- **适合**：全局基础样式（按钮、输入框、徽章）在非框架 HTML 中复用
- **不适合**：Vue/React 项目中，优先封装为组件 `<BaseButton>` 而非 @apply

---

## 七、JIT (Just-In-Time) 模式原理

Tailwind v3+ 默认使用 JIT 引擎：

```
传统模式:
  编译时生成完整 CSS（包含所有可能的类） → 然后用 PurgeCSS 删除未使用的
  缺点：开发阶段 CSS 文件巨大（几 MB），编译慢

JIT 模式:
  扫描源码中实际使用的类 → 按需生成 CSS
  优点：
  ✅ 开发阶段 CSS 也是最小化的
  ✅ 支持任意值 bg-[#1da1f2]、w-[calc(100%-2rem)]
  ✅ 编译速度极快
  ✅ 所有变体都可用（不需要在配置中手动启用）
```

```html
<!-- JIT 支持任意值，不需要预定义 -->
<div class="w-[calc(100vw-280px)] h-[37px] bg-[#1da1f2] grid-cols-[1fr_2fr_1fr]">
    <!-- 任何值都可以写在方括号里 -->
</div>
```

---

## 八、实战布局案例

### 8.1 Dashboard 侧边栏 + 内容区

```html
<div class="flex h-screen bg-slate-100 dark:bg-slate-900">
    <!-- 侧边栏（固定宽度） -->
    <aside class="w-64 flex-shrink-0 bg-slate-800 text-white p-4 space-y-2
                  hidden md:block">
        <h2 class="text-lg font-bold mb-4">Dashboard</h2>
        <a href="#" class="block rounded-lg px-3 py-2 bg-blue-600">首页</a>
        <a href="#" class="block rounded-lg px-3 py-2 hover:bg-slate-700">用户</a>
        <a href="#" class="block rounded-lg px-3 py-2 hover:bg-slate-700">设置</a>
    </aside>
    
    <!-- 主内容区（自适应宽度） -->
    <main class="flex-1 overflow-auto p-6">
        <h1 class="text-2xl font-bold text-slate-900 dark:text-white mb-6">
            概览
        </h1>
        <!-- 响应式卡片网格 -->
        <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
            <div class="rounded-xl bg-white dark:bg-slate-800 p-4 shadow-sm">
                <p class="text-sm text-slate-500">用户总数</p>
                <p class="text-3xl font-bold">1,234</p>
            </div>
            <!-- 更多卡片... -->
        </div>
    </main>
</div>
```

---

## 九、CSS 方案对比

| 特性 | Tailwind CSS | CSS Modules | styled-components |
|------|-------------|-------------|-------------------|
| 方式 | 原子类 (Utility) | 模块化 CSS 文件 | JS 中写 CSS (CSS-in-JS) |
| 作用域 | 全局类名 | 自动局部作用域 | 自动局部作用域 |
| 运行时开销 | 无 | 无 | 有（生成样式） |
| 动态样式 | 类名切换 | 条件拼接 | JS 变量插入 |
| 学习曲线 | 需记忆类名 | 传统 CSS | 需学 tagged template |
| 包体积 | 极小（JIT 按需） | 取决于使用 | 含运行时库 |
| **推荐场景** | 快速开发、设计系统 | 传统项目 | 需要高度动态样式 |

> **在 Vue 项目中**：`<style scoped>` + Tailwind 是最主流的组合方案。

---

## 导航

⬅️ 上一篇 [[02-CSS盒模型与Flex网格布局|CSS 盒模型]] ｜ ➡️ 下一篇 [[04-JS基础语法与异步请求|JS基础语法]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
