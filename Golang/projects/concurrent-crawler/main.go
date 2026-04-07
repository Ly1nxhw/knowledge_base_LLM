// 并发爬虫 — Go Phase 2 综合项目
//
// 综合运用: goroutine, channel, context, sync, rate limiting
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ============================================================
// 数据模型
// ============================================================

// CrawlTask 爬取任务
type CrawlTask struct {
	URL   string
	Depth int
}

// CrawlResult 爬取结果
type CrawlResult struct {
	URL        string
	StatusCode int
	Title      string
	Links      []string
	Depth      int
	Duration   time.Duration
	Error      error
}

// ============================================================
// Crawler 爬虫核心
// ============================================================

type Crawler struct {
	client     *http.Client
	visited    sync.Map        // URL 去重
	maxDepth   int
	numWorkers int
	rateLimit  time.Duration   // 每次请求间隔

	// 统计
	totalRequests atomic.Int64
	successCount  atomic.Int64
	failCount     atomic.Int64
}

func NewCrawler(numWorkers, maxDepth int, rps int, timeout time.Duration) *Crawler {
	rateLimit := time.Duration(0)
	if rps > 0 {
		rateLimit = time.Second / time.Duration(rps)
	}

	return &Crawler{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		maxDepth:   maxDepth,
		numWorkers: numWorkers,
		rateLimit:  rateLimit,
	}
}

// Crawl 启动爬取
func (c *Crawler) Crawl(ctx context.Context, startURL string) []CrawlResult {
	tasks := make(chan CrawlTask, 100)
	results := make(chan CrawlResult, 100)
	newTasks := make(chan []CrawlTask, 100)

	var allResults []CrawlResult
	var resultsMu sync.Mutex

	// 启动 worker pool
	var wg sync.WaitGroup
	for i := 0; i < c.numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			c.worker(ctx, workerID, tasks, results, newTasks)
		}(i)
	}

	// 启动结果收集器
	done := make(chan struct{})
	go func() {
		for result := range results {
			resultsMu.Lock()
			allResults = append(allResults, result)
			resultsMu.Unlock()
		}
		close(done)
	}()

	// 提交初始任务
	c.visited.Store(normalizeURL(startURL), true)
	tasks <- CrawlTask{URL: startURL, Depth: 0}
	pendingCount := int64(1)

	// 任务分发循环
	go func() {
		for batch := range newTasks {
			for _, task := range batch {
				normalized := normalizeURL(task.URL)
				if _, loaded := c.visited.LoadOrStore(normalized, true); !loaded {
					atomic.AddInt64(&pendingCount, 1)
					select {
					case tasks <- task:
					case <-ctx.Done():
						return
					}
				}
			}
			if atomic.AddInt64(&pendingCount, -1) <= 0 {
				close(tasks)
				return
			}
		}
	}()

	// 等待所有 worker 完成
	wg.Wait()
	close(results)
	close(newTasks)
	<-done

	return allResults
}

// worker 工作协程
func (c *Crawler) worker(ctx context.Context, id int, tasks <-chan CrawlTask, results chan<- CrawlResult, newTasks chan<- []CrawlTask) {
	// 限流 ticker
	var ticker *time.Ticker
	if c.rateLimit > 0 {
		ticker = time.NewTicker(c.rateLimit)
		defer ticker.Stop()
	}

	for task := range tasks {
		// 检查 context 取消
		select {
		case <-ctx.Done():
			return
		default:
		}

		// 限流
		if ticker != nil {
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}

		// 爬取
		result := c.fetch(ctx, task)
		c.totalRequests.Add(1)

		if result.Error != nil {
			c.failCount.Add(1)
		} else {
			c.successCount.Add(1)
		}

		results <- result

		// 提交新发现的链接
		if result.Error == nil && task.Depth < c.maxDepth && len(result.Links) > 0 {
			var childTasks []CrawlTask
			for _, link := range result.Links {
				childTasks = append(childTasks, CrawlTask{
					URL:   link,
					Depth: task.Depth + 1,
				})
			}
			select {
			case newTasks <- childTasks:
			case <-ctx.Done():
				return
			}
		} else {
			// 没有子任务，减少 pending 计数
			select {
			case newTasks <- nil:
			case <-ctx.Done():
				return
			}
		}
	}
}

// fetch 执行 HTTP 请求并提取信息
func (c *Crawler) fetch(ctx context.Context, task CrawlTask) CrawlResult {
	start := time.Now()
	result := CrawlResult{
		URL:   task.URL,
		Depth: task.Depth,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", task.URL, nil)
	if err != nil {
		result.Error = fmt.Errorf("creating request: %w", err)
		result.Duration = time.Since(start)
		return result
	}
	req.Header.Set("User-Agent", "GoCrawler/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("fetching: %w", err)
		result.Duration = time.Since(start)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	// 只处理 HTML 内容
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		result.Duration = time.Since(start)
		return result
	}

	// 读取 body（限制大小）
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024)) // 最多 1MB
	if err != nil {
		result.Error = fmt.Errorf("reading body: %w", err)
		result.Duration = time.Since(start)
		return result
	}

	bodyStr := string(body)
	result.Title = extractTitle(bodyStr)
	result.Links = extractLinks(bodyStr, task.URL)
	result.Duration = time.Since(start)
	return result
}

// Stats 返回统计信息
func (c *Crawler) Stats() (total, success, fail int64) {
	return c.totalRequests.Load(), c.successCount.Load(), c.failCount.Load()
}

// ============================================================
// 辅助函数
// ============================================================

var (
	titleRe = regexp.MustCompile(`(?i)<title[^>]*>(.*?)</title>`)
	linkRe  = regexp.MustCompile(`(?i)href=["']([^"'#]+)["']`)
)

func extractTitle(html string) string {
	matches := titleRe.FindStringSubmatch(html)
	if len(matches) > 1 {
		title := strings.TrimSpace(matches[1])
		if len(title) > 100 {
			title = title[:100] + "..."
		}
		return title
	}
	return ""
}

func extractLinks(html, baseURL string) []string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil
	}

	matches := linkRe.FindAllStringSubmatch(html, -1)
	seen := make(map[string]bool)
	var links []string

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		href := match[1]

		// 解析相对 URL
		parsed, err := url.Parse(href)
		if err != nil {
			continue
		}

		resolved := base.ResolveReference(parsed)

		// 只保留同域 HTTP/HTTPS 链接
		if (resolved.Scheme != "http" && resolved.Scheme != "https") ||
			resolved.Host != base.Host {
			continue
		}

		normalized := normalizeURL(resolved.String())
		if !seen[normalized] {
			seen[normalized] = true
			links = append(links, resolved.String())
		}
	}

	return links
}

func normalizeURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	u.Fragment = ""
	u.RawQuery = ""
	return strings.TrimRight(u.String(), "/")
}

// ============================================================
// main
// ============================================================

func main() {
	// 配置
	startURL := "https://go.dev"
	numWorkers := 3
	maxDepth := 1
	rps := 5 // 每秒最多 5 个请求
	timeout := 10 * time.Second

	fmt.Println("🕷️  Go 并发爬虫")
	fmt.Printf("   起始 URL:  %s\n", startURL)
	fmt.Printf("   Worker 数: %d\n", numWorkers)
	fmt.Printf("   最大深度:  %d\n", maxDepth)
	fmt.Printf("   限速:      %d req/s\n", rps)
	fmt.Printf("   超时:      %v\n", timeout)
	fmt.Println()

	// 创建带超时的 context
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// 创建爬虫并启动
	crawler := NewCrawler(numWorkers, maxDepth, rps, timeout)
	start := time.Now()
	results := crawler.Crawl(ctx, startURL)
	elapsed := time.Since(start)

	// 打印结果
	fmt.Println("\n📊 爬取结果:")
	fmt.Println(strings.Repeat("─", 80))
	for _, r := range results {
		status := "✅"
		if r.Error != nil {
			status = "❌"
		}
		title := r.Title
		if title == "" {
			title = "(无标题)"
		}
		if len(title) > 50 {
			title = title[:50] + "..."
		}
		fmt.Printf("%s [%3d] D%d %6dms %-50s %s\n",
			status, r.StatusCode, r.Depth, r.Duration.Milliseconds(), title, truncateURL(r.URL, 60))
		if r.Error != nil {
			fmt.Printf("   ↳ 错误: %v\n", r.Error)
		}
	}

	// 统计
	total, success, fail := crawler.Stats()
	fmt.Println(strings.Repeat("─", 80))
	fmt.Printf("📈 统计: 总请求=%d, 成功=%d, 失败=%d, 耗时=%v\n", total, success, fail, elapsed)
}

func truncateURL(u string, maxLen int) string {
	if len(u) <= maxLen {
		return u
	}
	return u[:maxLen-3] + "..."
}
