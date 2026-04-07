// Package main 演示 goroutine, channel, select 以及常见并发模式
package main

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// ============================================================
// 1. Goroutine 基础与 WaitGroup
// ============================================================

func demoGoroutineBasics() {
	fmt.Println("=== Goroutine 基础 ===")
	fmt.Printf("CPU 核心数: %d, GOMAXPROCS: %d\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			fmt.Printf("  goroutine %d 完成 (total goroutines: %d)\n", id, runtime.NumGoroutine())
		}(i)
	}
	wg.Wait()
	fmt.Println("所有 goroutine 完成")
}

// ============================================================
// 2. Channel 通信模式
// ============================================================

// 生成器模式
func fibonacci(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		a, b := 0, 1
		for i := 0; i < n; i++ {
			ch <- a
			a, b = b, a+b
		}
	}()
	return ch
}

// Pipeline 模式
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func filterEven(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

func demoChannelPatterns() {
	fmt.Println("\n=== Channel 模式 ===")

	// 生成器
	fmt.Print("Fibonacci: ")
	for v := range fibonacci(10) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// Pipeline
	fmt.Print("Pipeline (1-10, 平方, 过滤偶数): ")
	pipeline := filterEven(square(generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)))
	for v := range pipeline {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}

// ============================================================
// 3. Fan-out / Fan-in
// ============================================================

func fanOutFanIn() {
	fmt.Println("\n=== Fan-out / Fan-in ===")

	jobs := make(chan int, 20)
	results := make(chan string, 20)

	// Fan-out: 3 个 worker
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobs {
				time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
				results <- fmt.Sprintf("worker-%d 处理了 job-%d", workerID, job)
			}
		}(w)
	}

	// 提交任务
	for i := 1; i <= 9; i++ {
		jobs <- i
	}
	close(jobs)

	// 等待所有 worker 完成后关闭 results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Fan-in: 收集结果
	for result := range results {
		fmt.Printf("  %s\n", result)
	}
}

// ============================================================
// 4. Select 多路复用与超时
// ============================================================

func demoSelect() {
	fmt.Println("\n=== Select 多路复用 ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "来自 channel 1"
	}()
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "来自 channel 2"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Printf("  收到: %s\n", msg)
		case msg := <-ch2:
			fmt.Printf("  收到: %s\n", msg)
		case <-time.After(500 * time.Millisecond):
			fmt.Println("  超时!")
		}
	}
}

// ============================================================
// 5. Worker Pool
// ============================================================

type Task struct {
	ID   int
	Data int
}

type Result struct {
	TaskID int
	Output int
}

func workerPool(numWorkers int, tasks []Task) []Result {
	taskCh := make(chan Task, len(tasks))
	resultCh := make(chan Result, len(tasks))

	// 启动 worker
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range taskCh {
				// 模拟耗时计算
				time.Sleep(10 * time.Millisecond)
				resultCh <- Result{
					TaskID: task.ID,
					Output: task.Data * task.Data,
				}
			}
		}(i)
	}

	// 提交任务
	for _, task := range tasks {
		taskCh <- task
	}
	close(taskCh)

	// 等待完成
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 收集结果
	var results []Result
	for r := range resultCh {
		results = append(results, r)
	}
	return results
}

func demoWorkerPool() {
	fmt.Println("\n=== Worker Pool ===")
	tasks := make([]Task, 10)
	for i := range tasks {
		tasks[i] = Task{ID: i + 1, Data: i + 1}
	}

	start := time.Now()
	results := workerPool(3, tasks)
	elapsed := time.Since(start)

	for _, r := range results {
		fmt.Printf("  Task %2d: %d² = %d\n", r.TaskID, r.TaskID, r.Output)
	}
	fmt.Printf("  3 workers, 10 tasks, 耗时: %v\n", elapsed)
}

// ============================================================
// 6. Context 取消
// ============================================================

func demoContext() {
	fmt.Println("\n=== Context 取消 ===")

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			select {
			case <-time.After(time.Duration(100*(id+1)) * time.Millisecond):
				fmt.Printf("  worker %d 完成\n", id)
			case <-ctx.Done():
				fmt.Printf("  worker %d 被取消: %v\n", id, ctx.Err())
			}
		}(i)
	}
	wg.Wait()
}

// ============================================================
// 7. 并发安全：Mutex vs Atomic
// ============================================================

func demoConcurrencySafety() {
	fmt.Println("\n=== Mutex vs Atomic 性能对比 ===")

	const iterations = 100_000

	// Mutex 版本
	var mu sync.Mutex
	var mutexCounter int
	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			mutexCounter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	mutexDuration := time.Since(start)

	// Atomic 版本
	var atomicCounter atomic.Int64
	start = time.Now()
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomicCounter.Add(1)
		}()
	}
	wg.Wait()
	atomicDuration := time.Since(start)

	fmt.Printf("  Mutex:  counter=%d, 耗时=%v\n", mutexCounter, mutexDuration)
	fmt.Printf("  Atomic: counter=%d, 耗时=%v\n", atomicCounter.Load(), atomicDuration)
}

// ============================================================
// 8. 信号量限制并发
// ============================================================

func demoSemaphore() {
	fmt.Println("\n=== 信号量限流 ===")

	sem := make(chan struct{}, 3) // 最多 3 个并发
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sem <- struct{}{} // 获取
			fmt.Printf("  goroutine %d 开始 (并发数: %d)\n", id, len(sem))
			time.Sleep(50 * time.Millisecond)
			<-sem // 释放
		}(i)
	}
	wg.Wait()
	fmt.Println("  所有任务完成")
}

// ============================================================
// main
// ============================================================

func main() {
	demoGoroutineBasics()
	demoChannelPatterns()
	fanOutFanIn()
	demoSelect()
	demoWorkerPool()
	demoContext()
	demoConcurrencySafety()
	demoSemaphore()
}
