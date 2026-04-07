// Package main 演示 Go 控制流与函数的核心概念
package main

import (
	"fmt"
	"strings"
	"time"
)

// ============================================================
// 练习1：实现高阶函数 Map, Filter, Reduce
// ============================================================

// Map 将函数 f 应用到 slice 的每个元素，返回新 slice
func Map(s []int, f func(int) int) []int {
	result := make([]int, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}

// Filter 筛选满足条件的元素
func Filter(s []int, predicate func(int) bool) []int {
	result := make([]int, 0)
	for _, v := range s {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce 将 slice 归约为单个值
func Reduce(s []int, initial int, f func(int, int) int) int {
	result := initial
	for _, v := range s {
		result = f(result, v)
	}
	return result
}

func demoHigherOrderFunctions() {
	fmt.Println("=== 高阶函数 Map/Filter/Reduce ===")
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// Map: 每个元素乘以 2
	doubled := Map(nums, func(n int) int { return n * 2 })
	fmt.Printf("Map (*2):    %v\n", doubled)

	// Filter: 只保留偶数
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Filter (偶数): %v\n", evens)

	// Reduce: 求和
	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("Reduce (求和): %d\n", sum)

	// 组合使用：偶数的平方和
	squareSum := Reduce(
		Map(
			Filter(nums, func(n int) bool { return n%2 == 0 }),
			func(n int) int { return n * n },
		),
		0,
		func(acc, n int) int { return acc + n },
	)
	fmt.Printf("偶数平方和:   %d\n", squareSum) // 4+16+36+64+100 = 220
}

// ============================================================
// 练习2：计时装饰器
// ============================================================

// WithTiming 返回一个包装了计时逻辑的新函数
func WithTiming(name string, fn func()) func() {
	return func() {
		start := time.Now()
		fn()
		elapsed := time.Since(start)
		fmt.Printf("[%s] 执行耗时: %v\n", name, elapsed)
	}
}

func demoTimingDecorator() {
	fmt.Println("\n=== 计时装饰器 ===")

	// 原始函数
	heavyWork := func() {
		total := 0
		for i := 0; i < 10_000_000; i++ {
			total += i
		}
		fmt.Printf("计算结果: %d\n", total)
	}

	// 用装饰器包装
	timedWork := WithTiming("heavyWork", heavyWork)
	timedWork()
}

// ============================================================
// 练习3：Functional Options 模式 — HTTPClient
// ============================================================

// HTTPClient 配置
type HTTPClient struct {
	baseURL    string
	timeout    time.Duration
	maxRetries int
	headers    map[string]string
	userAgent  string
}

// ClientOption 定义配置函数类型
type ClientOption func(*HTTPClient)

func WithBaseURL(url string) ClientOption {
	return func(c *HTTPClient) {
		c.baseURL = url
	}
}

func WithTimeout(d time.Duration) ClientOption {
	return func(c *HTTPClient) {
		c.timeout = d
	}
}

func WithMaxRetries(n int) ClientOption {
	return func(c *HTTPClient) {
		c.maxRetries = n
	}
}

func WithHeader(key, value string) ClientOption {
	return func(c *HTTPClient) {
		c.headers[key] = value
	}
}

func WithUserAgent(ua string) ClientOption {
	return func(c *HTTPClient) {
		c.userAgent = ua
	}
}

// NewHTTPClient 使用 Functional Options 创建 HTTPClient
func NewHTTPClient(opts ...ClientOption) *HTTPClient {
	client := &HTTPClient{
		baseURL:    "http://localhost",
		timeout:    30 * time.Second,
		maxRetries: 3,
		headers:    make(map[string]string),
		userAgent:  "GoLearning/1.0",
	}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

func (c *HTTPClient) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("HTTPClient {\n"))
	sb.WriteString(fmt.Sprintf("  baseURL:    %s\n", c.baseURL))
	sb.WriteString(fmt.Sprintf("  timeout:    %v\n", c.timeout))
	sb.WriteString(fmt.Sprintf("  maxRetries: %d\n", c.maxRetries))
	sb.WriteString(fmt.Sprintf("  userAgent:  %s\n", c.userAgent))
	sb.WriteString(fmt.Sprintf("  headers:    %v\n", c.headers))
	sb.WriteString("}")
	return sb.String()
}

func demoFunctionalOptions() {
	fmt.Println("\n=== Functional Options 模式 ===")

	// 使用默认配置
	defaultClient := NewHTTPClient()
	fmt.Printf("默认客户端:\n%s\n\n", defaultClient)

	// 自定义配置
	customClient := NewHTTPClient(
		WithBaseURL("https://api.example.com"),
		WithTimeout(10*time.Second),
		WithMaxRetries(5),
		WithUserAgent("MyApp/2.0"),
		WithHeader("Authorization", "Bearer token123"),
		WithHeader("Accept", "application/json"),
	)
	fmt.Printf("自定义客户端:\n%s\n", customClient)
}

// ============================================================
// 练习4：defer 与 panic 恢复
// ============================================================

// SafeExecute 安全执行函数，捕获 panic 并返回错误
func SafeExecute(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	fn()
	return nil
}

func demoDeferAndRecover() {
	fmt.Println("\n=== defer 与 panic 恢复 ===")

	// 正常执行
	err := SafeExecute(func() {
		fmt.Println("正常执行的函数")
	})
	fmt.Printf("正常执行结果: err=%v\n", err)

	// panic 恢复
	err = SafeExecute(func() {
		panic("something went wrong!")
	})
	fmt.Printf("panic 恢复结果: err=%v\n", err)

	// 演示 defer 执行顺序 (LIFO)
	fmt.Println("\n--- defer LIFO 顺序 ---")
	fmt.Println("开始")
	defer fmt.Println("main defer 1")
	defer fmt.Println("main defer 2")
	defer fmt.Println("main defer 3")
	fmt.Println("结束")
}

// ============================================================
// 额外：闭包与计数器
// ============================================================

// MakeCounter 返回一个计数器闭包
func MakeCounter(start int) (increment func() int, decrement func() int, value func() int) {
	count := start

	increment = func() int {
		count++
		return count
	}

	decrement = func() int {
		count--
		return count
	}

	value = func() int {
		return count
	}

	return
}

func demoClosureCounter() {
	fmt.Println("\n=== 闭包计数器 ===")
	inc, dec, val := MakeCounter(0)

	fmt.Printf("初始值: %d\n", val())
	fmt.Printf("递增: %d\n", inc())
	fmt.Printf("递增: %d\n", inc())
	fmt.Printf("递增: %d\n", inc())
	fmt.Printf("递减: %d\n", dec())
	fmt.Printf("当前值: %d\n", val())
}

// ============================================================
// main
// ============================================================

func main() {
	demoHigherOrderFunctions()
	demoTimingDecorator()
	demoFunctionalOptions()
	demoClosureCounter()
	demoDeferAndRecover()
}
