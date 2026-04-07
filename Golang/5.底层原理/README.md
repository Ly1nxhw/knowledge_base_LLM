---
tags:
  - golang
  - 底层原理
  - MOC
---

# 底层原理

> 贯穿内容：深入 Go 运行时与编译器，理解语言从内到外的工作机制。

## 章节目录

- [x] [[01-内存管理与GC]] — TCMalloc 三级分配、三色标记法、GC 调优、栈管理
- [x] [[02-接口底层实现]] — eface/iface、itab 方法表、动态派发、nil 陷阱
- [x] [[03-逃逸分析]] — 逃逸场景、`-gcflags="-m"`、优化策略
- [x] [[04-编译原理概述]] — 词法/语法/SSA、内联、BCE、交叉编译
- [x] [[05-性能优化与Profiling]] — benchmark、pprof、trace、优化方法论
