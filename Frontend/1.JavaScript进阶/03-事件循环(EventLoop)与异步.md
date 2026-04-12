---
tags:
  - Frontend
  - JavaScript
  - EventLoop
  - Promise
  - 异步
aliases:
  - 事件循环与异步
  - 事件循环
  - Event Loop
  - 微任务
  - 宏任务
phase: 1
---

# 03 - 事件循环 (Event Loop) 与异步

> **学习目标**：彻底理解 JavaScript 的单线程异步执行模型，搞懂为什么 `setTimeout(fn, 0)` 不是立即执行，掌握微任务与宏任务的优先级。

> [!info] 🔗 关联知识
> - async/await 用法 → [[04-JS基础语法与异步请求|Fetch 异步]]
> - 闭包在异步中的陷阱 → [[01-闭包与作用域链|循环闭包 Bug]]
> - Go 并发对比 → [[01-Goroutine调度模型(GMP)|GMP 调度]]
> - Vue nextTick 原理 → [[01-响应式原理(Proxy)|异步更新队列]]

---

## 一、JavaScript 是单线程的

### 1.1 为什么单线程？

JavaScript 诞生时的定位是"浏览器里操作 DOM 的脚本语言"。如果两个线程同时操作一个 DOM 节点（一个要删除，一个要修改），浏览器不知道该听谁的。所以**主线程只能有一个**。

```
Go 的方式：                    JS 的方式：
开 1000 个 goroutine          只有 1 个主线程
并行执行                      遇到耗时任务 → 交给浏览器后台
多核 CPU 充分利用              后台完成后 → 排队等主线程空闲再执行

Go 的"并行"                   JS 的"异步"
```

### 1.2 如果都在主线程跑会怎样？

```javascript
// 假设网络请求需要 3 秒
const data = syncFetch("/api/users"); // 如果同步 ← 整个页面卡死 3 秒！
document.title = data.name;           // 用户完全无法操作
```

所以 JS 必须异步：发请求的同时不阻塞，等结果回来了再处理。

---

## 二、事件循环机制

### 2.1 完整执行模型

```
┌──────────────────────────────────────────────────────┐
│                     JS 主线程                         │
│                                                      │
│    ┌────────────┐    取一个任务执行    ┌────────────┐  │
│    │  调用栈     │ ◀───────────────── │ 任务队列    │  │
│    │ (Call Stack)│                    │(Task Queue) │  │
│    └──────┬─────┘                    └──────▲──────┘  │
│           │                                 │         │
│    栈空了？│                                │ 回调    │
│    ┌──────▼─────┐                    ┌─────┴──────┐  │
│    │ 检查微任务   │ ──全部执行完──▶    │ Web APIs   │  │
│    │队列(全部清空)│                   │ (浏览器后台) │  │
│    └────────────┘                    │ setTimeout │  │
│                                      │ fetch      │  │
│    然后再去宏任务队列取下一个           │ DOM事件    │  │
│                                      └────────────┘  │
└──────────────────────────────────────────────────────┘
```

### 2.2 事件循环的步骤（一轮）

```
1. 执行当前同步代码（调用栈清空）
2. 清空微任务队列（Promise.then、queueMicrotask 等）【全部执行完】
3. 取一个宏任务执行（setTimeout、setInterval、DOM 事件回调等）【只取一个】
4. 回到步骤 2
```

---

## 三、宏任务 vs 微任务

| 类型 | 包含 | 优先级 |
|------|------|--------|
| **微任务** (Microtask) | `Promise.then/catch/finally`、`queueMicrotask`、`MutationObserver` | 🔥 高（每轮循环全部清空） |
| **宏任务** (Macrotask) | `setTimeout`、`setInterval`、I/O 回调、DOM 事件、`requestAnimationFrame` | 低（每轮只取一个） |

> **核心口诀**：同步 → 微任务（清空）→ 一个宏任务 → 微任务（清空）→ 一个宏任务 → ...

---

## 四、经典面试题逐步解析

### 4.1 基础题

```javascript
console.log("1");                          // 同步

setTimeout(() => console.log("2"), 0);     // 宏任务（扔到宏任务队列）

Promise.resolve().then(() => console.log("3")); // 微任务

console.log("4");                          // 同步

// 执行顺序：
// 第一步：执行同步代码 → 输出 "1", "4"
// 第二步：清空微任务 → 输出 "3"
// 第三步：取一个宏任务 → 输出 "2"
// 最终答案: 1 → 4 → 3 → 2
```

### 4.2 进阶题

```javascript
console.log("start");

setTimeout(() => {
    console.log("timeout1");
    Promise.resolve().then(() => console.log("promise inside timeout"));
}, 0);

Promise.resolve().then(() => {
    console.log("promise1");
    setTimeout(() => console.log("timeout2"), 0);
});

console.log("end");

// 分析：
// 同步阶段: "start" → "end"
// 微任务阶段: "promise1" （此时注册了 timeout2 到宏任务队列）
// 宏任务1: "timeout1" → 清微任务: "promise inside timeout"
// 宏任务2: "timeout2"

// 最终: start → end → promise1 → timeout1 → promise inside timeout → timeout2
```

---

## 五、async/await 的本质

`async/await` 不是新的异步机制，而是 Promise 的**语法糖**。

```javascript
async function example() {
    console.log("A");          // 同步执行
    
    const result = await fetch("/api");  // 遇到 await → 暂停，后面的代码变成微任务
    
    console.log("B");          // 等 fetch 完成后，作为微任务执行
    return result;
}

// 等价于：
function example() {
    console.log("A");
    
    return fetch("/api").then(result => {
        console.log("B");
        return result;
    });
}
```

> **关键理解**：`await` 后面的所有代码，本质上都被包进了 `.then()` 里，变成了**微任务**。

---

## 六、与 Go 并发模型的对比

| 维度 | JavaScript Event Loop | Go GMP 调度 |
|------|----------------------|-------------|
| 线程模型 | 单线程 + 异步回调 | 多线程 + goroutine |
| 并发原语 | Promise / async-await | goroutine / channel |
| 阻塞处理 | 绝不阻塞主线程（交给 Web APIs） | G 阻塞时 M 释放 P |
| 适用场景 | I/O 密集型（网络请求、用户交互） | I/O + CPU 密集型 |
| 调度器 | 浏览器/Node.js 的事件循环 | Go runtime 的 GMP 调度器 |

```
Go 的并发思维:                   JS 的异步思维:
"开一个 goroutine 去做"          "安排一个回调等结果"
go fetchUser(id)                fetch(url).then(callback)
result := <-ch                  const result = await fetch(url)
```

---

## 七、Node.js 事件循环 vs 浏览器事件循环

Node.js 的事件循环基于 libuv，有更细粒度的阶段：

```
Node.js 事件循环的 6 个阶段：

┌───────────────────────┐
│        timers          │  ← setTimeout/setInterval 回调
├───────────────────────┤
│    pending callbacks   │  ← 系统级回调（如 TCP 错误）
├───────────────────────┤
│     idle, prepare      │  ← 内部使用
├───────────────────────┤
│         poll           │  ← I/O 回调（fs.readFile 等）
├───────────────────────┤
│        check           │  ← setImmediate() 回调
├───────────────────────┤
│    close callbacks     │  ← socket.on('close') 等
└───────────────────────┘

每个阶段之间都会清空微任务队列！
```

### Node.js 特有 API

```javascript
// setImmediate — 在 poll 阶段完成后立即执行（check 阶段）
setImmediate(() => console.log('setImmediate'));

// process.nextTick — 比所有微任务都优先（每个阶段切换前执行）
process.nextTick(() => console.log('nextTick'));

// 优先级：process.nextTick > Promise.then > setImmediate > setTimeout
```

```javascript
// 经典面试题：输出顺序是什么？
setTimeout(() => console.log('timeout'), 0);
setImmediate(() => console.log('immediate'));

// 答案：不确定！取决于进入事件循环时 timer 是否已到期
// 但在 I/O 回调中，setImmediate 一定先于 setTimeout：
const fs = require('fs');
fs.readFile(__filename, () => {
    setTimeout(() => console.log('timeout'), 0);
    setImmediate(() => console.log('immediate'));
    // 一定是 immediate 先输出
});
```

---

## 八、async/await 的演化历程

```
回调地狱 → Promise 链 → Generator + co → async/await

// 1. 回调地狱（2010年代）
getUser(id, (user) => {
    getPosts(user.id, (posts) => {
        getComments(posts[0].id, (comments) => {
            // 嵌套越来越深...
        });
    });
});

// 2. Promise 链（ES2015）
getUser(id)
    .then(user => getPosts(user.id))
    .then(posts => getComments(posts[0].id))
    .then(comments => console.log(comments));

// 3. Generator + co 库（过渡方案）
const co = require('co');
co(function* () {
    const user = yield getUser(id);
    const posts = yield getPosts(user.id);
    const comments = yield getComments(posts[0].id);
});

// 4. async/await（ES2017，Generator + Promise 的语法糖）
async function main() {
    const user = await getUser(id);
    const posts = await getPosts(user.id);
    const comments = await getComments(posts[0].id);
}
```

---

## 九、queueMicrotask

```javascript
// ES2020 标准化的微任务 API（比 Promise.resolve().then 更语义化）
queueMicrotask(() => {
    console.log('微任务执行');
});

// 等价于（但更清晰）：
Promise.resolve().then(() => {
    console.log('微任务执行');
});
```

---

## 十、关键要点总结

| 要点 | 描述 |
|------|------|
| 单线程 | JS 主线程只有一个，靠异步避免阻塞 |
| 微任务 > 宏任务 | Promise.then 永远比 setTimeout 先执行 |
| 清空微任务 | 每轮循环必须把微任务队列全部清空 |
| await 本质 | 后面的代码变成 Promise.then 微任务 |
| 不要阻塞 | 长时间计算用 Web Worker 移到后台线程 |
| Node vs 浏览器 | Node 有 6 个阶段 + setImmediate + process.nextTick |

### 更多面试题

**Q: 以下代码输出顺序？**

```javascript
async function async1() {
    console.log('async1 start');
    await async2();
    console.log('async1 end');
}
async function async2() {
    console.log('async2');
}
console.log('script start');
setTimeout(() => console.log('setTimeout'), 0);
async1();
new Promise((resolve) => {
    console.log('promise1');
    resolve();
}).then(() => console.log('promise2'));
console.log('script end');

// 输出顺序：
// script start → async1 start → async2 → promise1 → script end
// → async1 end → promise2 → setTimeout
```

---

## 导航

⬅️ 上一篇 [[02-原型链与ES6类]] ｜ ➡️ 下一篇 [[01-基础类型与接口|TypeScript 基础]] ｜ 🏠 [[MOC-Frontend知识图谱|前端知识图谱]]
