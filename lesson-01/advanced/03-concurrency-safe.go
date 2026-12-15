package main

import (
	"fmt"
	"sync"
	"time"
)

// SafeCounter 使用Mutex的线程安全计数器
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{}
}

func (c *SafeCounter) Increment(m int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
	fmt.Printf("goroutine %d incremented counter %d\\n", m, c.count)
}

func (c *SafeCounter) GetCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func mutexDemo() {
	fmt.Println("===Mutex示例===")

	counter := NewSafeCounter()
	var wg sync.WaitGroup

	//启动多个协程并发增加计数器
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			counter.Increment(i)
		}(i)
	}
	wg.Wait()
	fmt.Printf("最终计数：%d (期望: 100)\n\n", counter.GetCount())
}

// SafeMap 使用RWMutex(读多写少)
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		data: make(map[string]int),
	}
}

func (m *SafeMap) Read(key string) int {
	m.mu.Lock()
	defer m.mu.RUnlock()
	return m.data[key]
}

func (m *SafeMap) Write(key string, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
}

func (m *SafeMap) WriteVerbose(label, key string, value int, hold time.Duration) {
	fmt.Printf("[%s] 准备写入 %q\n", label, key)
	m.mu.Lock()
	fmt.Printf("[%s] 获得写锁，开始写入 %q = %d\n", label, key, value)
	if hold > 0 {
		time.Sleep(hold)
	}
	m.data[key] = value
	fmt.Printf("[%s] 写入完成，释放写锁\n", label)
	m.mu.Unlock()
}

func (m *SafeMap) ReadVerbose(label, key string, hold time.Duration) int {
	fmt.Printf("[%s] 等待读锁以读取 %q\n", label, key)
	m.mu.RLock()
	fmt.Printf("[%s] 获得读锁，读取 %q\n", label, key)
	if hold > 0 {
		time.Sleep(hold)
	}
	value, ok := m.data[key]
	if ok {
		fmt.Printf("[%s] 读取结果 %q = %d\n", label, key, value)
	} else {
		fmt.Printf("[%s] %q 尚未写入\n", label, key)
		value = -1
	}
	fmt.Printf("[%s] 释放读锁 %q\n", label, key)
	m.mu.RUnlock()
	return value
}

func (m *SafeMap) GetAll() map[string]int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]int)
	for k, v := range m.data {
		result[k] = v
	}
	return result
}

func rwmutexDemo() {
	fmt.Println("=== RWMutex示例 ===")

	sm := NewSafeMap()
	var wg sync.WaitGroup
	fmt.Println("场景1：写锁独占，读操作需要等待写结束")

	wg.Add(1)
	go func() {
		defer wg.Done()
		sm.WriteVerbose("Writer#1", "shared", 42, 3000*time.Millisecond)
	}()

	time.Sleep(50 * time.Millisecond)

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sm.ReadVerbose(fmt.Sprintf("Reader#%d", id), "shared", 1500*time.Microsecond)
		}(i)
	}

	wg.Wait()
	fmt.Println("\n最终数据: ", sm.GetAll())
	fmt.Println()
}

// 并发安全的日志系统
type SafeLogger struct {
	mu      sync.RWMutex
	logs    []string
	maxSize int
}

func NewSafeLogger(maxSize int) *SafeLogger {
	return &SafeLogger{
		logs:    make([]string, 0),
		maxSize: maxSize,
	}
}

func (sl *SafeLogger) Log(message string) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	sl.logs = append(sl.logs, message)
	if len(sl.logs) > sl.maxSize {
		sl.logs = sl.logs[1:]
	}
}

func (sl *SafeLogger) GetAllLogs() []string {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	result := make([]string, len(sl.logs))
	copy(result, sl.logs)
	return result
}

func loggerDemo() {
	fmt.Println("===并发安全日志示例===")
	logger := NewSafeLogger(10)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			logger.Log(fmt.Sprintf("Log message %d from goroutine %d", id, id))
		}(i)
	}

	wg.Wait()

	//读取所有日志
	logs := logger.GetAllLogs()
	fmt.Printf("总共 %d 条日志（只保留最后十条）:\n", len(logs))
	for _, l := range logs {
		fmt.Println(" ", l)
	}
	fmt.Println()
}

func main() {
	//mutexDemo()
	//rwmutexDemo()
	loggerDemo()
}
