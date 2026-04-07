# 并发爬虫

> **Phase 2 项目**：综合运用 goroutine、channel、context、rate limiting 等并发模式。

## 功能特性

- ✅ Worker Pool 并发爬取
- ✅ Rate Limiting（令牌桶限流）
- ✅ Context 取消与超时控制
- ✅ URL 去重（sync.Map）
- ✅ 爬取深度限制
- ✅ 结果收集与统计

## 使用方法

```bash
go run . -url https://golang.org -workers 5 -depth 2 -rps 3 -timeout 30s
```

## 涵盖知识点

| 知识点 | 应用 |
|--------|------|
| Goroutine | Worker Pool |
| Channel | 任务分发与结果收集 |
| sync.WaitGroup | 等待 worker 完成 |
| sync.Map | URL 去重 |
| Context | 超时与取消控制 |
| Rate Limiting | 限制请求频率 |
| select | 多路复用 |
