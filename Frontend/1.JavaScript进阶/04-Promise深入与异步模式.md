---
tags:
  - Frontend
  - JavaScript
  - Promise
  - 异步
  - 并发控制
aliases:
  - Promise深入与异步模式
  - Promise.all
  - Promise.race
  - 并发控制
  - 错误传播
phase: 1
---

# 04 - Promise 深入与异步模式

> **学习目标**：深入理解 Promise 的内部机制、静态方法、错误传播链路、并发控制模式，掌握手写 Promise 的核心逻辑。

> [!info] 🔗 关联知识
> - 事件循环基础 → [[03-事件循环(EventLoop)与异步|微任务与宏任务]]
> - 闭包应用 → [[01-闭包与作用域链|回调与闭包]]
> - Go 并发对比 → goroutine + channel vs Promise + async/await
> - Vue 异步 → Suspense / async setup

---

## 一、Promise 三种状态

```
                     resolve(value)
    ┌──────────┐  ──────────────►  ┌──────────┐
    │  pending  │                   │ fulfilled │
    │  (等待中)  │                   │  (已兑现)  │
    └──────────┘                   └──────────┘
         │
         │  reject(reason)
         ▼
    ┌──────────┐
    │ rejected  │
    │  (已拒绝)  │
    └──────────┘

状态一旦改变就不可逆！fulfilled/rejected 统称 settled。
```

```javascript
const p = new Promise((resolve, reject) => {
    // executor 函数立即同步执行
    console.log('1. executor 同步执行');
    
    setTimeout(() => {
        resolve('成功');
        reject('失败');  // 无效！状态已经变成 fulfilled
    }, 100);
});

console.log('2. Promise 创建后');

p.then(val => console.log('3.', val));  // 微任务

// 输出: 1 → 2 → 3. 成功
```

---

## 二、Promise 静态方法全集

### 2.1 Promise.all — 全部成功才成功

```javascript
const urls = ['/api/users', '/api/posts', '/api/comments'];
const requests = urls.map(url => fetch(url).then(r => r.json()));

try {
    // 全部成功 → 返回结果数组（顺序与输入一致）
    const [users, posts, comments] = await Promise.all(requests);
} catch (error) {
    // 任意一个失败 → 立即 reject（快速失败）
    console.error('有请求失败:', error);
}
```

### 2.2 Promise.allSettled — 等全部完成（不管成败）

```javascript
const results = await Promise.allSettled([
    fetch('/api/users'),
    fetch('/api/broken'),  // 会失败
    fetch('/api/posts'),
]);

// results = [
//   { status: 'fulfilled', value: Response },
//   { status: 'rejected',  reason: Error },
//   { status: 'fulfilled', value: Response },
// ]

// 分离成功和失败
const succeeded = results.filter(r => r.status === 'fulfilled').map(r => r.value);
const failed = results.filter(r => r.status === 'rejected').map(r => r.reason);
```

### 2.3 Promise.race — 谁先完成用谁

```javascript
// 经典用途：请求超时控制
function fetchWithTimeout(url, ms) {
    return Promise.race([
        fetch(url),
        new Promise((_, reject) =>
            setTimeout(() => reject(new Error('请求超时')), ms)
        ),
    ]);
}

try {
    const response = await fetchWithTimeout('/api/data', 5000);
} catch (e) {
    console.error(e.message); // "请求超时" 或网络错误
}
```

### 2.4 Promise.any — 谁先成功用谁（ES2021）

```javascript
// 多个源取最快成功的那个（CDN 竞速）
try {
    const fastest = await Promise.any([
        fetch('https://cdn1.example.com/data.json'),
        fetch('https://cdn2.example.com/data.json'),
        fetch('https://cdn3.example.com/data.json'),
    ]);
    console.log('最快的 CDN 返回了:', fastest);
} catch (error) {
    // 全部失败才会 reject，error 是 AggregateError
    console.error('全部 CDN 失败:', error.errors);
}
```

### 2.5 对比速查表

| 方法 | 何时 resolve | 何时 reject | 返回值 |
|------|------------|------------|--------|
| `Promise.all` | 全部成功 | 任一失败（快速失败） | 结果数组 |
| `Promise.allSettled` | 全部完成 | 永不 reject | `{status, value/reason}[]` |
| `Promise.race` | 任一完成 | 任一完成 | 最快的结果 |
| `Promise.any` | 任一成功 | 全部失败 | 最快成功的结果 |

---

## 三、错误传播与处理链

```javascript
// Promise 错误会沿着链条向下传播，直到遇到 catch
fetch('/api/data')
    .then(res => res.json())      // 如果这里抛错...
    .then(data => process(data))   // 跳过
    .then(result => save(result))  // 跳过
    .catch(err => {                // 在这里被捕获
        console.error('链条中的错误:', err);
        return defaultValue;       // 返回值会让链条恢复
    })
    .then(val => {
        // catch 返回的值在这里可用
        console.log('恢复后:', val);
    });
```

### catch 的位置很重要

```javascript
// ❌ 反模式：每个 then 都 catch（冗余）
fetchData()
    .then(a => step1(a)).catch(handleErr)
    .then(b => step2(b)).catch(handleErr)
    .then(c => step3(c)).catch(handleErr);

// ✅ 推荐：统一在末尾 catch
fetchData()
    .then(a => step1(a))
    .then(b => step2(b))
    .then(c => step3(c))
    .catch(handleErr);

// ✅ async/await 更清晰
async function pipeline() {
    try {
        const a = await fetchData();
        const b = await step1(a);
        const c = await step2(b);
        return await step3(c);
    } catch (err) {
        handleErr(err);
    }
}
```

---

## 四、并发控制 — 限制并行数量

当有大量异步任务时（如批量上传 100 个文件），不能同时全部发出，需要限制并发数：

```javascript
async function asyncPool(limit, items, iteratorFn) {
    const results = [];
    const executing = new Set();
    
    for (const [index, item] of items.entries()) {
        // 创建 Promise
        const promise = iteratorFn(item, index).then(result => {
            executing.delete(promise);
            return result;
        });
        
        results.push(promise);
        executing.add(promise);
        
        // 达到并发上限时，等待最快完成的一个
        if (executing.size >= limit) {
            await Promise.race(executing);
        }
    }
    
    return Promise.all(results);
}

// 使用：最多同时 3 个请求
const urls = Array.from({ length: 100 }, (_, i) => `/api/item/${i}`);

const results = await asyncPool(3, urls, async (url) => {
    const res = await fetch(url);
    return res.json();
});
```

### 与 Go 的对比

```go
// Go 用带缓冲的 channel 控制并发
sem := make(chan struct{}, 3) // 最多 3 个并发

for _, url := range urls {
    sem <- struct{}{} // 获取令牌（满了就阻塞）
    go func(u string) {
        defer func() { <-sem }() // 释放令牌
        fetch(u)
    }(url)
}
```

---

## 五、Promise 实用模式

### 5.1 重试机制

```javascript
async function retry(fn, retries = 3, delay = 1000) {
    for (let i = 0; i < retries; i++) {
        try {
            return await fn();
        } catch (err) {
            if (i === retries - 1) throw err;
            console.warn(`第 ${i + 1} 次失败，${delay}ms 后重试...`);
            await new Promise(r => setTimeout(r, delay));
            delay *= 2; // 指数退避
        }
    }
}

// 使用
const data = await retry(() => fetch('/api/unstable').then(r => r.json()));
```

### 5.2 可取消的 Promise（AbortController）

```javascript
const controller = new AbortController();

// 5 秒后自动取消
setTimeout(() => controller.abort(), 5000);

try {
    const response = await fetch('/api/slow', {
        signal: controller.signal,
    });
    const data = await response.json();
} catch (err) {
    if (err.name === 'AbortError') {
        console.log('请求被取消');
    }
}

// 手动取消（如用户切换页面）
controller.abort();
```

### 5.3 串行执行 Promise 数组

```javascript
// 按顺序执行（不是并行）
async function serial(tasks) {
    const results = [];
    for (const task of tasks) {
        results.push(await task());
    }
    return results;
}

// 用 reduce 实现
function serialReduce(tasks) {
    return tasks.reduce(
        (chain, task) => chain.then(results =>
            task().then(result => [...results, result])
        ),
        Promise.resolve([])
    );
}
```

---

## 六、手写简版 Promise

```javascript
class MyPromise {
    #state = 'pending';
    #value = undefined;
    #callbacks = [];
    
    constructor(executor) {
        const resolve = (value) => {
            if (this.#state !== 'pending') return;
            this.#state = 'fulfilled';
            this.#value = value;
            this.#callbacks.forEach(cb => cb.onFulfilled(value));
        };
        
        const reject = (reason) => {
            if (this.#state !== 'pending') return;
            this.#state = 'rejected';
            this.#value = reason;
            this.#callbacks.forEach(cb => cb.onRejected(reason));
        };
        
        try {
            executor(resolve, reject);
        } catch (err) {
            reject(err);
        }
    }
    
    then(onFulfilled, onRejected) {
        return new MyPromise((resolve, reject) => {
            const handle = (callback, fallback) => (value) => {
                queueMicrotask(() => {
                    try {
                        if (typeof callback === 'function') {
                            const result = callback(value);
                            // 如果返回的是 Promise，等它完成
                            if (result instanceof MyPromise) {
                                result.then(resolve, reject);
                            } else {
                                resolve(result);
                            }
                        } else {
                            fallback(value);
                        }
                    } catch (err) {
                        reject(err);
                    }
                });
            };
            
            const onFulfilledWrapped = handle(onFulfilled, resolve);
            const onRejectedWrapped = handle(onRejected, reject);
            
            if (this.#state === 'fulfilled') {
                onFulfilledWrapped(this.#value);
            } else if (this.#state === 'rejected') {
                onRejectedWrapped(this.#value);
            } else {
                this.#callbacks.push({
                    onFulfilled: onFulfilledWrapped,
                    onRejected: onRejectedWrapped,
                });
            }
        });
    }
    
    catch(onRejected) {
        return this.then(null, onRejected);
    }
    
    finally(callback) {
        return this.then(
            value => MyPromise.resolve(callback()).then(() => value),
            reason => MyPromise.resolve(callback()).then(() => { throw reason; })
        );
    }
    
    static resolve(value) {
        if (value instanceof MyPromise) return value;
        return new MyPromise(resolve => resolve(value));
    }
    
    static reject(reason) {
        return new MyPromise((_, reject) => reject(reason));
    }
}
```

> 这个简版覆盖了 Promise 的核心逻辑：状态机、微任务调度、链式调用、错误传播。面试中能写出这个水平基本足够。

---

## 七、常见面试题

### Q1: Promise.resolve() 和 new Promise(resolve => resolve()) 有区别吗？

```javascript
// 当参数是 Promise 时有区别
const p = new Promise(resolve => resolve(1));

Promise.resolve(p) === p;  // true — 直接返回同一个 Promise

new Promise(resolve => resolve(p));
// 会多包一层，需要额外一个微任务周期来 unwrap
```

### Q2: then 中返回 Promise 和普通值的区别？

```javascript
// 返回普通值 → 下一个 then 同步拿到
.then(() => 42)
.then(val => console.log(val)); // 42

// 返回 Promise → 等 Promise 完成后才执行下一个 then
.then(() => fetch('/api'))
.then(response => console.log(response)); // Response 对象
```

### Q3: 如何让 Promise.all 即使部分失败也返回所有结果？

```javascript
// 方案1: 使用 Promise.allSettled（推荐）
const results = await Promise.allSettled(promises);

// 方案2: 给每个 Promise 包一层 catch
const safePromises = promises.map(p =>
    p.then(value => ({ ok: true, value }))
     .catch(error => ({ ok: false, error }))
);
const results = await Promise.all(safePromises);
```

---

## 导航

⬅️ [[03-事件循环(EventLoop)与异步]] | ➡️ [[05-Proxy与Reflect元编程]] | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
