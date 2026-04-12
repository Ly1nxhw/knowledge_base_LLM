---
tags:
  - Frontend
  - Vue3
  - 虚拟DOM
  - Diff算法
  - 性能优化
aliases:
  - 虚拟DOM与Diff算法
  - 虚拟DOM
  - Diff算法
  - VNode
phase: 2
---

# 02 - 虚拟DOM与Diff算法

> **学习目标**：理解虚拟DOM的设计动机、Vue3 的 VNode 结构，掌握核心Diff算法的双端比较策略。

> [!info] 🔗 关联知识
> - DOM 操作成本 → [[../../0.Web基础/01-HTML语义化与DOM树|DOM树]]
> - Vue 响应式触发更新 → [[01-响应式原理(Proxy)|响应式]]
> - 组件渲染流程 → [[02-组件化思想与组合式API|组件渲染]]

---

## 一、为什么需要虚拟DOM

### 1.1 真实DOM的操作成本

```javascript
// 真实DOM操作：触发重排(reflow) + 重绘(repaint)
const el = document.getElementById('app');
el.style.width = '100px';  // 修改几何属性 → 触发重排
el.style.color = 'red';    // 修改外观属性 → 触发重绘
// 两次操作可能触发两次布局计算和渲染
```

**DOM操作昂贵的原因**：
1. **跨层通信**：JS引擎 ↔ 渲染引擎（C++）↔ GPU，涉及上下文切换
2. **布局计算**：修改几何属性会触发整棵渲染树的重新布局
3. **样式计算**：重新计算CSS选择器匹配和级联

### 1.2 虚拟DOM的解决思路

```
数据变化 → 生成新VNode → Diff对比 → 计算最小DOM操作 → 批量更新
```

**核心优势**：
- 用JS对象的操作（快）替代DOM操作（慢）
- Diff算法找出最小变更集，减少实际DOM操作次数
- 批量异步更新，合并多次数据变化

---

## 二、Vue3 的 VNode 结构

### 2.1 VNode 定义

```typescript
// 简化版 VNode 结构（packages/runtime-core/src/vnode.ts）
interface VNode {
  // 类型标记
  __v_isVNode: true
  
  // 节点类型：Element/Component/Text/Comment等
  type: string | Component | typeof Symbol
  
  // 属性
  props: Record<string, any> | null
  
  // 子节点
  children: VNodeNormalizedChildren
  
  // 关键优化标记
  shapeFlag: number      // 子节点类型标记（文本/数组/插槽）
  patchFlag: number      // 需要Diff的属性标记
  
  // 真实DOM引用
  el: HTMLElement | null
  
  // 组件相关
  component: ComponentInternalInstance | null
  key: string | number | symbol | null
}
```

### 2.2 ShapeFlag 优化（Vue3 创新）

```javascript
// 用位运算标记VNode子节点类型，避免运行时装箱判断
const ShapeFlags = {
  TEXT_CHILDREN: 1,      // 001
  ARRAY_CHILDREN: 1 << 1, // 010
  SLOTS_CHILDREN: 1 << 2  // 100
}

// 快速判断：按位与运算
if (vnode.shapeFlag & ShapeFlags.TEXT_CHILDREN) {
  // 子节点是纯文本，直接设置textContent
}
```

### 2.3 PatchFlag 靶向更新（Vue3 优化）

```vue
<template>
  <!-- 编译时标记：只有class会变化 -->
  <div :class="dynamicClass" class="static">{{ text }}</div>
</template>

<!-- 编译后的VNode（带标记） -->
{
  type: 'div',
  props: { class: _normalizeClass(dynamicClass) },
  children: text,
  patchFlag: 2  // PatchFlags.CLASS = 1 << 1
}
```

**PatchFlags 类型**：
```javascript
const PatchFlags = {
  TEXT: 1,           // 文本内容变化
  CLASS: 1 << 1,     // class变化
  STYLE: 1 << 2,     // style变化
  PROPS: 1 << 3,     // 其他属性变化
  FULL_PROPS: 1 << 4,// 需要完整对比（有key或v-model）
  HYDRATE_EVENTS: 1 << 5,
  STABLE_FRAGMENT: 1 << 6,
  KEYED_FRAGMENT: 1 << 7,
  UNKEYED_FRAGMENT: 1 << 8,
  NEED_PATCH: 1 << 9,
  DYNAMIC_SLOTS: 1 << 10
}
```

---

## 三、Diff 算法核心

### 3.1 同层比较原则

```
真实DOM树            新VNode树
    A                   A
   / \                 / \
  B   C               D   C
 /                     \
D                       E

Diff只比较同层：
- A vs A（相同，递归比较子节点）
- B vs D（不同类型，替换整个子树）
- C vs C（相同，继续）
- D vs E（不同，替换）
```

**不做跨层移动的原因**：复杂度从O(n)变成O(n³)，实际业务中跨层移动场景极少。

### 3.2 双端比较算法（Vue2/Vue3 核心）

```javascript
// 对比两个子节点数组（简化版）
function diff(oldChildren, newChildren, parentEl) {
  let oldStartIdx = 0
  let oldEndIdx = oldChildren.length - 1
  let newStartIdx = 0
  let newEndIdx = newChildren.length - 1
  
  let oldStartVnode = oldChildren[oldStartIdx]
  let oldEndVnode = oldChildren[oldEndIdx]
  let newStartVnode = newChildren[newStartIdx]
  let newEndVnode = newChildren[newEndIdx]
  ])
  
  while (oldStartIdx <= oldEndIdx && newStartIdx <= newEndIdx) {
    // 1. 旧头 vs 新头
    if (sameVnode(oldStartVnode, newStartVnode)) {
      patch(oldStartVnode, newStartVnode)
      oldStartIdx++
      newStartIdx++
    }
    // 2. 旧尾 vs 新尾
    else if (sameVnode(oldEndVnode, newEndVnode)) {
      patch(oldEndVnode, newEndVnode)
      oldEndIdx--
      newEndIdx--
    }
    // 3. 旧头 vs 新尾（移动操作）
    else if (sameVnode(oldStartVnode, newEndVnode)) {
      patch(oldStartVnode, newEndVnode)
      parentEl.insertBefore(oldStartVnode.el, oldEndVnode.el.nextSibling)
      oldStartIdx++
      newEndIdx--
    }
    // 4. 旧尾 vs 新头（移动操作）
    else if (sameVnode(oldEndVnode, newStartVnode)) {
      patch(oldEndVnode, newStartVnode)
      parentEl.insertBefore(oldEndVnode.el, oldStartVnode.el)
      oldEndIdx--
      newStartIdx++
    }
    // 5. 四端都不同：暴力遍历
    else {
      // 建立旧节点的key索引图
      const keyToOldIdx = createKeyToOldIdx(oldChildren, oldStartIdx, oldEndIdx)
      const idxInOld = keyToOldIdx[newStartVnode.key]
      
      if (idxInOld === undefined) {
        // 新节点，创建插入
        createElm(newStartVnode, parentEl, oldStartVnode.el)
      } else {
        // 移动已有节点
        const vnodeToMove = oldChildren[idxInOld]
        patch(vnodeToMove, newStartVnode)
        parentEl.insertBefore(vnodeToMove.el, oldStartVnode.el)
        oldChildren[idxInOld] = undefined // 标记为已移动
      }
      newStartIdx++
    }
  }
  
  // 处理剩余节点
  if (newStartIdx <= newEndIdx) {
    // 新增节点
    addVnodes(parentEl, ...)
  }
  if (oldStartIdx <= oldEndIdx) {
    // 删除节点
    removeVnodes(oldChildren, oldStartIdx, oldEndIdx)
  }
}

// 判断是否为同一节点（key和type都相同）
function sameVnode(a, b) {
  return a.key === b.key && a.type === b.type
}
```

### 3.3 四种比较策略图解

```
初始：
旧：[a, b, c, d, e]     新：[b, c, f, d, e]
     ↑              ↑          ↑              ↑
   oldStart      oldEnd     newStart       newEnd

步骤1：a≠b, e≠e(a≠d?)，匹配到旧尾=新尾（e=e）
旧：[a, b, c, d, e]     新：[b, c, f, d, e]
     ↑           ↑          ↑           ↑
   oldStart   oldEnd     newStart    newEnd

步骤2：a≠b, d≠d，匹配到旧尾=新尾（d=d）
旧：[a, b, c, d]       新：[b, c, f]
     ↑        ↑            ↑       ↑

步骤3：a≠b, c≠f，匹配到旧头≠新头，无匹配
→ 进入暴力查找：在旧数组中找key=b，找到后移动到开头
```

---

## 四、Vue3 Diff 的优化改进

### 4.1 静态提升 (Static Hoisting)

```vue
<template>
  <div>
    <h1>Title</h1>        <!-- 静态节点 -->
    <p>{{ content }}</p> <!-- 动态节点 -->
  </div>
</template>

<!-- 编译结果 -->
const _hoisted_1 = createVNode("h1", null, "Title") // 提升到渲染函数外

function render() {
  return createVNode("div", null, [
    _hoisted_1,  // 直接复用，不参与Diff
    createVNode("p", null, content)
  ])
}
```

### 4.2 静态标记 (PatchFlag)

```vue
<div id="app" :class="cls">{{ msg }}</div>

<!-- 编译结果 -->
{
  type: 'div',
  props: {
    id: 'app',        // 静态属性，Diff时跳过
    class: cls        // 动态属性，需要更新
  },
  children: msg,
  patchFlag: 3       // TEXT | CLASS
}
```

**Diff时的处理**：
```javascript
if (n1.patchFlag === PatchFlags.CLASS) {
  // 只比较class，其他属性完全跳过
  if (n2.class !== n1.class) {
    el.className = n2.class
  }
  return
}
```

### 4.3 Fragments 和组件的优化

```vue
<template>
  <!-- 多个根元素（Fragment） -->
  <div>1</div>
  <div>2</div>
</template>

<!-- Vue2：需要包裹<div> -->
<!-- Vue3：Fragment类型，不需要额外DOM层 -->
```

---

## 五、源码走读：patch 函数

```javascript
// packages/runtime-core/src/renderer.ts
const patch = (
  n1,           // 旧VNode（首次渲染为null）
  n2,           // 新VNode
  container,    // 容器DOM
  anchor = null,
  parentComponent = null,
  parentSuspense = null,
  isSVG = false,
  slotScopeIds = null,
  optimized = false
) => {
  // 类型不同，卸载旧节点
  if (n1 && !isSameVNodeType(n1, n2)) {
    anchor = getNextHostNode(n1)
    unmount(n1, parentComponent, parentSuspense, true)
    n1 = null
  }
  
  const { type, ref, shapeFlag } = n2
  
  switch (type) {
    case Text:
      // 文本节点
      processText(n1, n2, container, anchor)
      break
    case Comment:
      // 注释节点
      processCommentNode(n1, n2, container, anchor)
      break
    case Static:
      // 静态节点（已提升）
      if (n1 == null) {
        mountStaticNode(n2, container, anchor, isSVG)
      }
      break
    case Fragment:
      // Fragment（多根节点）
      processFragment(...)
      break
    default:
      if (shapeFlag & ShapeFlags.ELEMENT) {
        // 普通元素
        processElement(n1, n2, container, anchor, ...)
      } else if (shapeFlag & ShapeFlags.COMPONENT) {
        // 组件
        processComponent(n1, n2, container, anchor, ...)
      }
  }
  
  // 处理ref
  setRef(ref, n1 && n1.ref, n2)
}
```

---

## 六、性能对比数据

| 场景 | Vue2 | Vue3 | 优化点 |
|------|------|------|--------|
| 静态内容 | 参与Diff | 完全跳过 | 静态提升 |
| 1000个节点class变化 | 对比所有属性 | 只对比class | PatchFlag |
| 列表重排 | O(n²) 最坏情况 | O(n) | 双端比较+key |
| 首次渲染 | 创建所有VNode | 复用静态VNode | 编译时优化 |

---

## 七、最佳实践

### 7.1 正确使用key

```vue
<!-- ✅ 正确使用 -->
<div v-for="item in list" :key="item.id">
  {{ item.name }}
</div>

<!-- ❌ 错误：用index作为key -->
<div v-for="(item, index) in list" :key="index">
  <!-- 列表重排时会产生不必要的DOM移动 -->
</div>
```

### 7.2 避免不必要的响应式包装

```vue
<script setup>
// ✅ 纯展示数据不需要响应式
const columns = ['name', 'age', 'email']

// ❌ 不需要这样
const columns = ref(['name', 'age', 'email'])
</script>
```

---

## 八、Vue 3 vs React Diff 策略对比

| | Vue 3 | React |
|---|-------|-------|
| Diff 粒度 | 编译期标记动态节点（PatchFlag） | 运行时全量 Diff |
| 静态优化 | 静态提升 + Block Tree | 无（需手动 React.memo） |
| 列表 Diff | 双端比较 + 最长递增子序列 | 单向链表 + Fiber 调度 |
| 更新策略 | 精确知道哪些节点需要更新 | 从 root 开始递归对比 |
| 优先级调度 | 无（同步更新） | Fiber 支持时间切片和优先级 |

> **核心区别**：Vue 3 靠编译器在构建时做优化（"编译时框架"），React 靠运行时 Fiber 架构做调度（"运行时框架"）。

---

## 九、常见面试题

### Q1: 为什么需要虚拟 DOM？直接操作真实 DOM 不行吗？

- 真实 DOM 操作代价很高（触发重排重绘）
- VDOM 在 JS 层做 Diff，计算出最小变更集，再批量更新真实 DOM
- VDOM 还提供了跨平台能力（SSR、小程序、原生渲染）

### Q2: 为什么 v-for 的 key 不能用 index？

```
列表 [A, B, C] → 删除 B → [A, C]

用 index 做 key：
  key=0: A → A  ✓（复用）
  key=1: B → C  ✗（以为是更新，实际应该是删除 B）
  key=2: C → 无  （删除）
→ 结果：更新了 B 的内容为 C，删除了原来的 C — 效率低 + 可能 bug

用 id 做 key：
  key=a: A → A  ✓（复用）
  key=b: B → 无  （删除 B）✓
  key=c: C → C  ✓（复用）
→ 结果：精确删除 B，其他节点不动
```

### Q3: Vue 3 的编译优化具体做了什么？

1. **静态提升 (hoistStatic)**：静态节点只创建一次，渲染时直接复用
2. **PatchFlag**：标记动态绑定类型（TEXT=1, CLASS=2, STYLE=4...），Diff 时只比较标记的部分
3. **Block Tree**：收集动态节点到 Block 数组，跳过整棵静态子树
4. **缓存事件处理器**：`@click="handler"` 的处理函数会被缓存，避免子组件因 props 变化而重新渲染

---

## 导航

⬅️ [[01-响应式原理(Proxy)]] | ➡️ [[02-组件化思想与组合式API]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
