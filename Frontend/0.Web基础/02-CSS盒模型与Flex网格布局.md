---
tags:
  - Frontend
  - Web基础
  - CSS
  - Flexbox
aliases:
  - CSS盒模型与Flex网格布局
  - CSS 布局
  - 盒模型
phase: 0
---

# 02 - CSS 盒模型与 Flex 网格布局

> **学习目标**：彻底理解前端排版万物之源——盒模型，掌握 Flex 弹性布局，摆脱“瞎改 margin 撞运气”的困境。

> [!info] 🔗 关联知识
> - 标记语言目标 → [[01-HTML语义化与DOM树|DOM 操作]]
> - 生产力工具 → [[03-TailwindCSS快速入门|Tailwind 类名对应]]

---

## 一、一切皆盒子 (Box Model)

在 CSS 的世界里，页面上的**每一个** HTML 元素（无论是字、图片、还是按钮），都是一个矩形的“盒子”。不懂盒模型，一切布局调试都是盲人摸象。

### 1.1 盒子的四层解剖图

```text
 ┌───────────────────────────────────────────────┐
 │               Margin (外边距 - 透明)           │
 │   ┌───────────────────────────────────────┐   │
 │   │         Border (边框 - 有粗细和颜色)        │   │
 │   │   ┌───────────────────────────────┐   │   │
 │   │   │     Padding (内边距 - 填充物)    │   │   │
 │   │   │   ┌───────────────────────┐   │   │   │
 │   │   │   │      Content (内容)     │   │   │   │
 │   │   │   │     文 字 图 片         │   │   │   │
 │   │   │   └───────────────────────┘   │   │   │
 │   │   └───────────────────────────────┘   │   │
 │   └───────────────────────────────────────┘   │
 └───────────────────────────────────────────────┘
```

- **Content**：真正的核心区，你设置的 `width` 和 `height` 最开始指的就是它。
- **Padding**：内容到边框之间的空白距离（就像快递盒里的泡沫）。
- **Border**：盒子的边框实体。
- **Margin**：这个盒子跟其他盒子之间的推开距离。

### 1.2 现代 CSS 必写防坑代码：`box-sizing`

默认情况下的巨大坑：如果给一个框设置 `width: 100px`，然后加了 `padding: 20px`，这个框实际会变成 `140px` 宽！这会导致布局经常被撑爆。

**现代前端第一准则：改用 `border-box`**

```css
/* 让所有元素的 width/height 包含 padding 和 border */
/* 这样设置 width: 100px，它就永远是 100px。如果你加内边距，内容区会自动被挤压缩小。 */
* {
    box-sizing: border-box;
}
```

---

## 二、定位机制 (Positioning)

有时我们需要弹窗覆盖在页面上，或者让导航栏固定在顶部，这就需要脱离常规的文档流（盒子从上往下叠的规律）。

| 值 | 表现说明 |
|----|----------|
| `static` | 默认值，安分守己地呆在排版文档流里，设置 top/left 无效。 |
| `relative` | **相对定位**。还是占着原来的坑位，但是本体可以相对原来的位置偏移（top/left）。**更重要的是，它经常作为绝对定位的"参考系参照物"。** |
| `absolute` | **绝对定位**。彻底脱离排版，悬空。它会往上找祖先元素中第一个被设置了定位（relative/absolute 等）的元素，把它当坐标系原点。如果找不到，就以整个页面为原点。 |
| `fixed` | **固定定位**。死死钉在浏览器的视口（窗口）上，页面怎么滚动它都不动（常用于返回顶部按钮、顶栏）。 |
| `sticky` | **粘性定位**。平时像 static，一旦页面滚动把它快推出视野时，它会像 fixed 一样粘在窗口边缘（常用于悬浮的侧边导航/表格表头）。 |

---

## 三、神兵利器：Flex 弹性布局

十年前前端排版痛苦不堪（依靠 float 浮动），现在 90% 的布局都可以用一行 `display: flex;` 搞定。

### 3.1 容器属性 (写在父级盒子上的)

```css
.container {
    display: flex;             /* 激活黑魔法，里面的子元素默认为横向排列 */
    flex-direction: row;       /* row (横向), column (纵向), row-reverse (反着排) */
    
    /* 主轴对齐方式 (X轴，如果方向是row的话) */
    justify-content: center;   /* 居中 */
                             /* flex-start(左对齐), flex-end(右对齐) */
                             /* space-between (两端对齐，中间间距一样) */
                             /* space-around (每个孩子周围间距一样) */
    
    /* 侧轴对齐方式 (Y轴) */
    align-items: center;       /* 上下居中 ★★★ 用得最多 */
                             /* stretch (默认，强行把孩子拉得和父亲一样高) */
    
    /* 子盒子超出了宽度，要不要换行？ */
    flex-wrap: wrap;           /* nowarp(默认死不换行，强行挤在一起), wrap(换行) */
    
    /* 孩子们之间的间隙 (这个最好用了) */
    gap: 16px; 
}
```

> **高频面试/实用技巧：如何让一个东西在页面正中间绝对居中？**
> ```css
> .parent {
>     display: flex;
>     justify-content: center; /* 水平居中 */
>     align-items: center;     /* 垂直居中 */
>     height: 100vh;           /* 高度占满全屏可视区 */
> }
> ```

### 3.2 子元素属性 (针对容器里某个孩子特殊定制)

```css
.child {
    /* flex: <flex-grow> <flex-shrink> <flex-basis> 的缩写 */
    flex: 1;  /* 常用写法：占据容器的剩余所有空间。如果几个孩子都是 1，他们平分空间 */
}
```

---

## 四、CSS 选择器（怎么"选中"你要修饰的元素）

不知道选择器 = 不知道 CSS 该写给谁。

```css
/* 1. 标签选择器 —— 选中所有该标签 */
p { color: red; }           /* 所有 <p> 变红 */

/* 2. 类选择器 (.) —— 最常用！ */
.card { border-radius: 8px; }  /* 所有 class="card" 的元素 */

/* 3. ID 选择器 (#) —— 唯一标识 */
#main-title { font-size: 32px; }

/* 4. 后代选择器 (空格) */
.sidebar a { color: blue; }    /* sidebar 里面所有层级的 <a> */

/* 5. 直接子级 (>) */
.nav > li { list-style: none; } /* nav 的直接子 <li>，不包含更深层 */

/* 6. 伪类 (:) */
a:hover { text-decoration: underline; }  /* 鼠标悬停时 */
li:first-child { font-weight: bold; }    /* 第一个子元素 */
input:focus { outline: 2px solid blue; }  /* 获得焦点时 */

/* 7. 伪元素 (::) */
p::before { content: "👉 "; }    /* 在段落前插入内容 */

/* 8. 组合 */
.card .title { ... }    /* card 内部的 title */
.btn.primary { ... }    /* 同时拥有 btn 和 primary 两个类 */
```

> **Tailwind 映射**：Tailwind 的 `hover:bg-blue-500` 最终编译成 `.hover\:bg-blue-500:hover { background-color: ... }`，本质上就是选择器。

---

## 五、CSS 单位（数字后面跟什么？）

| 单位 | 含义 | 使用场景 |
|------|------|---------|
| `px` | 像素（绝对单位） | 边框、阴影等固定尺寸 |
| `rem` | 相对根元素字号（默认 1rem = 16px） | **推荐**：字体、间距，全局可控 |
| `em` | 相对**父元素**字号 | 组件内部相对间距 |
| `%` | 相对父元素 | 宽度自适应（`width: 50%`） |
| `vw` / `vh` | 视口宽/高的百分比 | 全屏布局（`height: 100vh`） |
| `fr` | 弹性份额（仅用于 Grid） | 网格列分配 |

```css
/* Tailwind 的数字系统就是 rem：p-4 = padding: 1rem = 16px */
/* 1单位 = 0.25rem = 4px：p-1=4px, p-2=8px, p-4=16px, p-8=32px */
```

---

## 六、颜色与字体

```css
/* 颜色表示法 */
color: red;                     /* 命名色（不推荐，太少） */
color: #3b82f6;                 /* 十六进制（最常用） */
color: rgb(59, 130, 246);       /* RGB */
color: rgba(59, 130, 246, 0.5); /* 带透明度 */
color: hsl(217, 91%, 60%);     /* 色相-饱和度-亮度（设计师爱用） */

/* 字体 */
font-family: 'Inter', sans-serif;   /* 优先 Inter，没有就用系统无衬线 */
font-size: 1rem;                     /* 16px */
font-weight: 700;                    /* 粗细：400正常 700加粗 */
line-height: 1.5;                    /* 行高：1.5 倍字号 */
```

---

## 七、过渡与动画 (Transition & Animation)

### 7.1 过渡（从 A 状态平滑地变到 B 状态）

```css
.button {
    background-color: #3b82f6;
    transform: scale(1);
    transition: all 0.3s ease;   /* 所有属性变化时，0.3秒平滑过渡 */
}

.button:hover {
    background-color: #2563eb;
    transform: scale(1.05);      /* 鼠标悬停放大 5% */
}
/* Tailwind 等价：transition-all duration-300 hover:scale-105 */
```

### 7.2 关键帧动画

```css
@keyframes fadeIn {
    from { opacity: 0; transform: translateY(20px); }
    to   { opacity: 1; transform: translateY(0); }
}

.card {
    animation: fadeIn 0.5s ease forwards;
}
```

---

## 八、CSS Grid 网格布局（补充）

Flex 擅长一维排列（一行或一列），Grid 擅长二维布局（行和列同时控制）。

```css
.grid-container {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;   /* 三等分列 */
    grid-template-columns: 200px 1fr 1fr;  /* 第一列固定200px，剩余平分 */
    grid-template-columns: repeat(3, 1fr); /* 和第一行等价 */
    gap: 16px;                             /* 行列间距 */
}

/* Tailwind 等价 */
/* class="grid grid-cols-3 gap-4" */
```

```
Grid 布局效果:
┌──────┬──────┬──────┐
│  1   │  2   │  3   │
├──────┼──────┼──────┤
│  4   │  5   │  6   │
└──────┴──────┴──────┘
```

> **何时用 Flex vs Grid？**
> - 一行内排列几个元素（导航栏、按钮组）→ Flex
> - 整页布局或卡片矩阵（Dashboard、图库）→ Grid

---

## 八、Grid 高级用法

### 8.1 命名区域布局 (grid-template-areas)

```css
.dashboard {
    display: grid;
    grid-template-areas:
        "header header header"
        "sidebar main   main"
        "sidebar footer footer";
    grid-template-columns: 250px 1fr 1fr;
    grid-template-rows: 60px 1fr 40px;
    min-height: 100vh;
    gap: 8px;
}

.header  { grid-area: header;  }
.sidebar { grid-area: sidebar; }
.main    { grid-area: main;    }
.footer  { grid-area: footer;  }
```

### 8.2 auto-fill vs auto-fit — 响应式卡片

```css
/* auto-fill: 尽可能多列，空列保留空间 */
.card-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 16px;
}

/* auto-fit: 尽可能多列，空列被折叠（子项会拉伸填满） */
.card-grid-fit {
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
}
```

> `repeat(auto-fill, minmax(250px, 1fr))` 是最常用的响应式卡片布局，不需要媒体查询即可自适应。

---

## 九、CSS 变量 (Custom Properties)

```css
/* 在 :root 上定义全局变量 */
:root {
    --color-primary: #3b82f6;
    --color-bg: #ffffff;
    --color-text: #1f2937;
    --radius: 8px;
    --shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

/* 深色主题：重新赋值变量 */
:root[data-theme="dark"] {
    --color-primary: #60a5fa;
    --color-bg: #0f172a;
    --color-text: #e2e8f0;
    --shadow: 0 2px 8px rgba(0, 0, 0, 0.4);
}

/* 使用变量 */
.card {
    background: var(--color-bg);
    color: var(--color-text);
    border-radius: var(--radius);
    box-shadow: var(--shadow);
}

.btn-primary {
    background: var(--color-primary);
    /* 可以在 calc() 中使用 */
    padding: calc(var(--radius) / 2) var(--radius);
}
```

```javascript
// JS 切换主题
document.documentElement.setAttribute('data-theme', 'dark');

// JS 读取/设置 CSS 变量
const root = document.documentElement;
root.style.setProperty('--color-primary', '#ef4444');
getComputedStyle(root).getPropertyValue('--color-primary');
```

---

## 十、层叠上下文与 z-index

### 10.1 什么是层叠上下文？

层叠上下文 (Stacking Context) 决定了元素在 Z 轴方向上的堆叠顺序。以下属性会创建新的层叠上下文：

```css
/* 这些都会创建新的层叠上下文 */
.creates-stacking-context {
    position: relative; z-index: 1;  /* position + z-index（非 auto） */
    opacity: 0.99;                   /* opacity < 1 */
    transform: translateZ(0);        /* transform 非 none */
    filter: blur(0);                 /* filter 非 none */
    isolation: isolate;              /* isolation: isolate */
}
```

### 10.2 层叠顺序（从低到高）

```
1. 背景和边框（层叠上下文根元素）
2. z-index 为负值的子元素
3. 块级盒子（普通流中的 block）
4. 浮动盒子（float）
5. 行内盒子（inline/inline-block）
6. z-index: 0 / auto
7. z-index 为正值的子元素
```

> **常见 bug**：两个元素的 z-index 比较，必须在**同一个层叠上下文**内才有效。父容器的 `z-index: 1` 会限制子元素的 z-index 范围。

---

## 十一、BFC（块格式化上下文）

BFC (Block Formatting Context) 是一个独立的渲染区域，内部元素不影响外部。

### 11.1 触发条件

```css
/* 以下任一条件都会创建 BFC */
.bfc {
    overflow: hidden;         /* 最常用的触发方式 */
    overflow: auto;
    display: flow-root;       /* 最纯粹的方式，无副作用 */
    display: flex;
    display: grid;
    float: left;              /* 不推荐 */
    position: absolute;
}
```

### 11.2 BFC 解决的经典问题

```css
/* 问题1: margin 合并（两个相邻兄弟元素的 margin 会折叠） */
.parent {
    display: flow-root;  /* 创建 BFC，阻止子元素 margin 穿透 */
}

/* 问题2: 浮动元素导致父容器高度塌陷 */
.clearfix {
    display: flow-root;  /* 父容器变为 BFC，自动包含浮动子元素 */
}

/* 问题3: 文字环绕浮动元素 → 让文字区域变成 BFC */
.text-area {
    overflow: hidden;  /* 文字不再环绕左侧浮动元素 */
}
```

---

## 十二、媒体查询与响应式设计

### 12.1 常用断点

```css
/* 移动优先：从小屏往上写 */
.container { padding: 16px; }

@media (min-width: 640px)  { /* sm: 手机横屏/小平板 */ }
@media (min-width: 768px)  { /* md: 平板 */ }
@media (min-width: 1024px) { /* lg: 笔记本 */ }
@media (min-width: 1280px) { /* xl: 桌面 */ }
@media (min-width: 1536px) { /* 2xl: 大屏 */ }

/* 实战：响应式导航 */
.nav { display: none; }
.hamburger { display: block; }

@media (min-width: 768px) {
    .nav { display: flex; }
    .hamburger { display: none; }
}
```

### 12.2 其他媒体查询

```css
/* 深色模式偏好 */
@media (prefers-color-scheme: dark) {
    :root { --color-bg: #0f172a; }
}

/* 减少动画偏好（无障碍） */
@media (prefers-reduced-motion: reduce) {
    * { animation: none !important; transition: none !important; }
}

/* 容器查询（CSS 新特性，比媒体查询更精确） */
.card-container { container-type: inline-size; }

@container (min-width: 400px) {
    .card { flex-direction: row; }
}
```

---

## 十三、常见面试题

### Q1: BFC 的触发条件和作用？

- **触发**：`overflow: hidden/auto`、`display: flow-root/flex/grid`、`float`、`position: absolute/fixed`
- **作用**：防止 margin 合并、包含浮动、阻止文字环绕

### Q2: 实现水平垂直居中的方案有哪些？

```css
/* 方案1: Flex（最推荐） */
.parent { display: flex; justify-content: center; align-items: center; }

/* 方案2: Grid */
.parent { display: grid; place-items: center; }

/* 方案3: 绝对定位 + transform */
.child { position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%); }

/* 方案4: 绝对定位 + margin auto */
.child { position: absolute; inset: 0; margin: auto; width: 200px; height: 100px; }
```

### Q3: Flex: 1 代表什么？

`flex: 1` 是 `flex-grow: 1; flex-shrink: 1; flex-basis: 0%` 的简写。意思是：在剩余空间中等比例分配，起始宽度为 0（纯粹按比例分配）。

### Q4: `box-sizing: border-box` 和 `content-box` 的区别？

- **`content-box`**（默认）：width/height 只包含内容，padding 和 border 额外增加总尺寸
- **`border-box`**：width/height 包含 content + padding + border，总尺寸固定

### Q5: CSS 选择器优先级如何计算？

`!important > 内联样式(1000) > ID选择器(100) > 类/伪类/属性(10) > 标签/伪元素(1) > 通配符(0)`

---

## 导航

⬅️ 上一篇 [[01-HTML语义化与DOM树|HTML与DOM]] ｜ ➡️ 下一篇 [[03-TailwindCSS快速入门|Tailwind 入门]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
