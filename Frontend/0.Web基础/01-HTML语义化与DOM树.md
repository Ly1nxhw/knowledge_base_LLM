---
tags:
  - Frontend
  - Web基础
  - HTML
  - DOM
aliases:
  - HTML语义化与DOM树
  - HTML 语义化
  - DOM 树
phase: 0
---

# 01 - HTML 语义化与 DOM 树

> **学习目标**：掌握 HTML 的核心结构，理解什么是"语义化"，并深刻认识 DOM 树是如何构成的。

> [!info] 🔗 关联知识
> - CSS 样式作用目标 → [[02-CSS盒模型与Flex网格布局|CSS选择器]]
> - JS 操作页面基础 → [[04-JS基础语法与异步请求|DOM操作]]
> - Vue 虚拟节点基础 → [[../3.Vue3核心/02-虚拟DOM与Diff算法|虚拟DOM]]

---

## 一、网页的骨架：HTML

HTML (HyperText Markup Language) 不是编程语言，而是一种**标记语言**。它像是在给一篇文章做“高亮标注”，告诉浏览器哪些是标题，哪些是段落，哪些是图片。

### 1.1 基本模板结构

```html
<!DOCTYPE html>  <!-- 声明这是 HTML5 文档 -->
<html lang="zh-CN">  <!-- 根元素，整个网页的起点 -->
<head>
    <!-- 不在页面上显示的信息（元数据/Meta） -->
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>我的第一个网页</title>
</head>
<body>
    <!-- 真正显示在浏览器窗口里的内容 -->
    <h1>你好，世界！</h1>
    <p>这是一段文本。</p>
</body>
</html>
```

---

## 二、HTML 语义化，为什么重要？

早期的网页，大家喜欢用 `<div>` (区块) 和 `<span>` (行内文本) 走天下。
```html
<!-- ❌ 非语义化的糟糕写法（虽然样式能用 CSS 调得一样）： -->
<div class="header">页面头部</div>
<div class="nav">导航栏</div>
<div class="main-content">
  <div class="article-title">文章标题</div>
</div>
```

**HTML5 语义化**是指：用正确的标签做正确的事。

```html
<!-- ✅ 语义化的优秀写法： -->
<header>页面头部</header>
<nav>导航栏</nav>
<main>
  <h1>文章标题</h1>
  <article>文章内容</article>
</main>
<footer>页脚</footer>
```

### 为什么必须语义化？
1. **开发者易读**：看代码一目了然结构。
2. **SEO（搜索引擎优化）**：Google 爬虫看不懂 CSS，它只看标签。它知道 `<h1>` 是最重要的，`<article>` 里面是核心内容。
3. **无障碍访问（a11y）**：屏幕阅读器（供视障人士使用）会根据标签朗读内容。

---

## 三、常用核心标签清单

| 类别 | 标签 | 作用 |
|------|------|------|
| **骨架类** | `<header>`, `<footer>`, `<main>`, `<section>`, `<nav>` | 划分页面大区域 |
| **文本块类** | `<h1>`~`<h6>` | 标题（H1全局只能有一个） |
| | `<p>` | 段落文本 (Paragraph) |
| | `<ul>`, `<ol>`, `<li>` | 无序列表、有序列表及列表项 |
| **行内/交互类** | `<a>` | 超链接 (Anchor)，通过 `href` 属性跳转 |
| | `<img>` | 图片，通过 `src` 指定路径，**必须带 `alt`** |
| | `<button>` | 可点击的按钮 |
| | `<span>` | 没有任何意义的行内容器，纯用于加 CSS |
| | `<div>` | 没有任何意义的块级容器，纯用于布局 |
| **表单类** | `<form>`, `<input>`, `<textarea>`, `<select>` | 用于输入和提交数据 |

---

## 四、认识 DOM 树 (Document Object Model)

浏览器在读取到你的 HTML 文件后，不会把它当作一堆死文本，而是会把它们解析成一棵**倒挂的树形结构**，这就是 DOM 树。

```html
<html>
  <head>
    <title>Demo</title>
  </head>
  <body>
    <h1>你好</h1>
    <p>段落</p>
  </body>
</html>
```

它在内存中长这样（树）：
```
                 Document (文档根节点)
                    │
                  HTML
                 /    \
             HEAD      BODY
              │        /   \
            TITLE     H1    P
              │       │     │
           "Demo"   "你好" "段落"
```

### 为什么 DOM 树很重要？
1. **CSS 渲染基础**：CSS 规则本质上是在这棵树的节点上挂载“颜色、大小”等属性。
2. **JS 交互基础**：JavaScript 也是在这棵树里找节点。“帮我找到树上的那个 H1，把它的字改成‘再见’”。
3. **性能瓶颈**：操作 DOM 是前端最消耗性能的事情。Vue3 的价值就在于，它在内存里自己建了一棵假树（Virtual DOM），算好怎么改代价最小后，再一次性去改真树。

---

## 五、HTML5 新语义标签

除了基础的 `<header>`/`<nav>`/`<main>` 外，HTML5 还提供了一批极实用的交互和媒体标签：

### 5.1 `<dialog>` — 原生弹窗

```html
<dialog id="myDialog">
    <h2>确认删除？</h2>
    <p>此操作不可撤销</p>
    <form method="dialog">
        <button value="cancel">取消</button>
        <button value="confirm">确认</button>
    </form>
</dialog>

<button onclick="document.getElementById('myDialog').showModal()">
    打开弹窗
</button>

<script>
const dialog = document.getElementById('myDialog');
dialog.addEventListener('close', () => {
    console.log('用户选择了:', dialog.returnValue); // "cancel" 或 "confirm"
});
</script>
```

> 使用原生 `<dialog>` 可以自动获得遮罩层、焦点管理、Esc 关闭等能力，不需要第三方弹窗库。

### 5.2 `<details>` / `<summary>` — 折叠内容

```html
<details>
    <summary>点击展开更多信息</summary>
    <p>这里是隐藏的详细内容，展开后才显示。</p>
    <p>无需 JavaScript，浏览器原生支持！</p>
</details>

<!-- 默认展开 -->
<details open>
    <summary>FAQ: 什么是语义化？</summary>
    <p>语义化就是用正确的标签做正确的事。</p>
</details>
```

### 5.3 `<picture>` / `<source>` — 响应式图片

```html
<!-- 根据屏幕尺寸和格式能力，让浏览器自动选最优图片 -->
<picture>
    <source media="(min-width: 800px)" srcset="hero-large.webp" type="image/webp">
    <source media="(min-width: 800px)" srcset="hero-large.jpg">
    <source srcset="hero-small.webp" type="image/webp">
    <img src="hero-small.jpg" alt="首页大图" loading="lazy">
</picture>
```

> `loading="lazy"` 是原生懒加载属性，图片进入视口时才开始下载，极大提升首屏性能。

---

## 六、表单高级用法

### 6.1 HTML5 表单验证属性

```html
<form id="registerForm">
    <!-- required: 必填 -->
    <input type="text" name="username" required minlength="3" maxlength="20"
           placeholder="用户名（3-20字符）">
    
    <!-- type="email": 浏览器自动校验邮箱格式 -->
    <input type="email" name="email" required placeholder="邮箱">
    
    <!-- pattern: 正则表达式校验 -->
    <input type="tel" name="phone" pattern="^1[3-9]\d{9}$"
           placeholder="手机号" title="请输入11位手机号">
    
    <!-- type="number": 数字输入 -->
    <input type="number" name="age" min="1" max="150" step="1">
    
    <!-- type="date/time/color 等 -->
    <input type="date" name="birthday">
    <input type="color" name="theme" value="#3b82f6">
    
    <button type="submit">提交</button>
</form>

<!-- CSS 利用伪类显示验证状态 -->
<style>
input:valid   { border-color: green; }
input:invalid { border-color: red; }
</style>
```

### 6.2 FormData API — JS 获取表单数据

```javascript
const form = document.getElementById('registerForm');
form.addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const formData = new FormData(form);
    // 获取字段值
    console.log(formData.get('username'));
    console.log(formData.get('email'));
    
    // 转为普通对象
    const data = Object.fromEntries(formData);
    // { username: "Alice", email: "a@b.com", ... }
    
    // 直接发送给后端（自动处理 Content-Type 为 multipart/form-data）
    await fetch('/api/register', { method: 'POST', body: formData });
    
    // 或者发 JSON
    await fetch('/api/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
    });
});
```

### 6.3 `<fieldset>` 分组表单

```html
<form>
    <fieldset>
        <legend>基本信息</legend>
        <input type="text" name="name" placeholder="姓名">
        <input type="email" name="email" placeholder="邮箱">
    </fieldset>
    <fieldset disabled>  <!-- disabled 可以一次性禁用整组 -->
        <legend>高级设置（暂不可用）</legend>
        <input type="text" name="api_key" placeholder="API Key">
    </fieldset>
</form>
```

---

## 七、SEO Meta 标签实战

```html
<head>
    <!-- 基础 SEO -->
    <title>我的AI助手 - 智能对话平台</title>
    <meta name="description" content="基于大语言模型的智能对话平台，支持代码生成、文档问答">
    <meta name="keywords" content="AI,ChatGPT,大语言模型,LLM">
    
    <!-- Open Graph（Facebook/微信分享卡片） -->
    <meta property="og:title" content="我的AI助手">
    <meta property="og:description" content="智能对话平台">
    <meta property="og:image" content="https://example.com/og-image.png">
    <meta property="og:url" content="https://example.com">
    <meta property="og:type" content="website">
    
    <!-- Twitter Card -->
    <meta name="twitter:card" content="summary_large_image">
    <meta name="twitter:title" content="我的AI助手">
    <meta name="twitter:image" content="https://example.com/twitter-card.png">
    
    <!-- 移动端必备 -->
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    
    <!-- 搜索引擎控制 -->
    <meta name="robots" content="index, follow">
    <link rel="canonical" href="https://example.com/page">
    
    <!-- 结构化数据 (JSON-LD) — 让 Google 显示富摘要 -->
    <script type="application/ld+json">
    {
        "@context": "https://schema.org",
        "@type": "WebApplication",
        "name": "我的AI助手",
        "description": "基于大语言模型的智能对话平台",
        "url": "https://example.com"
    }
    </script>
</head>
```

---

## 八、无障碍 ARIA 属性基础

ARIA (Accessible Rich Internet Applications) 让动态交互内容对屏幕阅读器可理解：

```html
<!-- role: 告诉辅助设备这个元素的角色 -->
<div role="alert">操作成功！</div>
<div role="navigation">...</div>
<div role="dialog" aria-modal="true">弹窗内容</div>

<!-- aria-label: 给没有可见文字的元素加标签 -->
<button aria-label="关闭弹窗">
    <svg><!-- X 图标 --></svg>
</button>

<!-- aria-hidden: 对辅助设备隐藏装饰性内容 -->
<span aria-hidden="true">🔥</span>

<!-- aria-expanded: 标记展开/折叠状态 -->
<button aria-expanded="false" aria-controls="menu">菜单</button>
<ul id="menu" hidden>
    <li>选项1</li>
    <li>选项2</li>
</ul>

<!-- aria-live: 动态内容变化时通知屏幕阅读器 -->
<div aria-live="polite" id="status">
    <!-- JS 更新这里的文本时，屏幕阅读器会朗读 -->
</div>
```

> **最佳实践**：优先使用语义化 HTML 标签（`<button>`、`<nav>`、`<dialog>`），只在语义标签无法满足时才使用 ARIA 属性。"No ARIA is better than bad ARIA."

---

## 九、常见面试题

### Q1: 块级元素 vs 行内元素的区别？

| 特性 | 块级元素 (Block) | 行内元素 (Inline) |
|------|-----------------|------------------|
| 示例 | `<div>`, `<p>`, `<h1>`, `<section>` | `<span>`, `<a>`, `<strong>`, `<img>` |
| 占据宽度 | 默认占满父容器一整行 | 只占内容宽度 |
| 换行 | 前后自动换行 | 不换行，和其他行内元素排一行 |
| 设置宽高 | 可以设置 width/height | 不能设置（`<img>` 是替换元素例外） |
| 嵌套规则 | 可以包含块级和行内 | 只能包含行内（`<a>` 除外，HTML5 允许） |

### Q2: `<img>` 的 alt 和 title 有什么区别？

- **`alt`**：图片加载失败时显示的替代文本；屏幕阅读器会朗读它；SEO 必须有
- **`title`**：鼠标悬停时显示的提示文本；对 SEO 和无障碍帮助不大

### Q3: HTML5 有哪些新增的语义化标签？

`<header>`, `<footer>`, `<nav>`, `<main>`, `<article>`, `<section>`, `<aside>`, `<figure>`, `<figcaption>`, `<details>`, `<summary>`, `<dialog>`, `<mark>`, `<time>`, `<progress>`, `<meter>`

### Q4: void 元素（自闭合标签）有哪些？

不需要闭合标签的元素：`<br>`, `<hr>`, `<img>`, `<input>`, `<link>`, `<meta>`, `<source>`, `<area>`, `<col>`, `<embed>`

### Q5: `data-*` 自定义属性有什么用？

```html
<div id="user" data-user-id="42" data-role="admin">Alice</div>

<script>
const el = document.getElementById('user');
console.log(el.dataset.userId); // "42"  （自动驼峰转换）
console.log(el.dataset.role);   // "admin"
</script>
```

---

## 导航

➡️ 下一篇 [[02-CSS盒模型与Flex网格布局|CSS 盒模型与结构]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
