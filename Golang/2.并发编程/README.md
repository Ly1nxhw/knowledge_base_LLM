# 并发编程

> Phase 2 核心内容：掌握 Go 的并发模型和常用模式。

## 章节目录

- [x] [01 - Goroutine 调度模型 (GMP)](01-Goroutine调度模型(GMP).md) — G/M/P 三者关系、Work Stealing、抢占
- [x] [02 - Channel 原理与模式](02-Channel原理与模式.md) — hchan 底层、Pipeline、Fan-out/Fan-in
- [x] [03 - sync 包详解](03-sync包详解.md) — Mutex、RWMutex、WaitGroup、Once、Pool、Map、atomic
- [x] [04 - Context 机制](04-Context机制.md) — 取消传播、超时控制、WithValue 最佳实践
- [x] [05 - 并发设计模式](05-并发设计模式.md) — Worker Pool、errgroup、Rate Limiter、熔断器、Singleflight

## 练习代码

- [concurrency_patterns](code/concurrency_patterns/) — 综合练习：goroutine、channel、Pipeline、Worker Pool、Context、Mutex/Atomic

## 项目实战

- [并发爬虫](../projects/concurrent-crawler/) — 综合运用所有并发知识
