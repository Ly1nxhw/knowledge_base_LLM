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

## 导航

⬅️ 上一篇 [[02-CSS盒模型与Flex网格布局|CSS 盒模型]] ｜ ➡️ 下一篇 [[04-JS基础语法与异步请求|JS基础语法]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
