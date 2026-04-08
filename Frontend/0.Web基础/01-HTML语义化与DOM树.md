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

## 导航

➡️ 下一篇 [[02-CSS盒模型与Flex网格布局|CSS 盒模型与结构]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
