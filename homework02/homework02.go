package main

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// ## white_check_mark:指针
// 1. 题目 ：编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
// - 考察点 ：指针的使用、值传递与引用传递的区别。
func task01(i *int) int {
	*i += 10
	return *i
}

// 2. 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
// - 考察点 ：指针运算、切片操作。
func task02(s *[]int) []int {
	slice := *s            //直接取s的值
	for i := range slice { //i表示下标
		slice[i] *= 2
	}
	return slice
}

// ## white_check_mark:Goroutine
// 1. 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
// - 考察点 ： go 关键字的使用、协程的并发执行。
func task03() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		printEven()
	}()

	go func() {
		defer wg.Done()
		go printOdd()
	}()
	wg.Wait()
	fmt.Println()
}

func printEven() {
	for i := 2; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println("偶数：", i)
		}
	}
}

func printOdd() {
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			fmt.Println("奇数：", i)
		}
	}
}

// Task 2. 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
// - 考察点 ：协程原理、并发任务调度。
type Task func()

func task04(tasks []Task) {
	var wg sync.WaitGroup

	for i, task := range tasks {
		wg.Add(1)
		go func(id int, t Task) {
			defer wg.Done()
			start := time.Now()
			t()
			//任务执行时间
			duration := time.Since(start)
			fmt.Printf("任务 %d 执行完成，耗时：%v\n", id+1, duration)
		}(i, task)
	}
	wg.Wait()
}

// Shape ## white_check_mark:面向对象
// 1. 题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
// - 考察点 ：接口的定义与实现、面向对象编程风格。
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	width, height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}

// Person 2. 题目 ：使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
// - 考察点 ：组合的使用、方法接收者。
type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person     Person
	EmployeeID int
}

func (e Employee) PrintInfo() {
	fmt.Printf("员工：%s的年龄是：%d,职位编号是：%d\n", e.Person.Name, e.Person.Age, e.EmployeeID)
}

// ## white_check_mark:Channel
// 1. 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// - 考察点 ：通道的基本使用、协程间通信。
func task05() {
	c1 := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		defer close(c1)
		for i := 1; i <= 10; i++ {
			c1 <- i
		}
	}()

	go func() {
		defer wg.Done()
		for i := range c1 {
			fmt.Println(i)
		}
	}()
	wg.Wait()
}

// 2. 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
// - 考察点 ：通道的缓冲机制。
func task06() {
	c1 := make(chan int, 100)

	go func() {
		defer close(c1)
		for i := 1; i <= 100; i++ {
			c1 <- i
		}
	}()

	for i := range c1 {
		fmt.Println(i)
	}
}

// SafeMutex ## white_check_mark:锁机制
// 1. 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// - 考察点 ： sync.Mutex 的使用、并发数据安全。
type SafeMutex struct {
	mu    sync.Mutex
	count int
}

func NewSafeMutex() *SafeMutex {
	return &SafeMutex{}
}

func (m *SafeMutex) Inc() {
	for j := 0; j < 1000; j++ {
		m.mu.Lock()
		m.count++
		m.mu.Unlock()
	}
}

func (m *SafeMutex) GetCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.count
}

func task07() {
	m := NewSafeMutex()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Inc()
		}()
	}
	wg.Wait()
	fmt.Printf("非原子操作带锁最终的值：%d\n", m.GetCount())
}

// 2. 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
// - 考察点 ：原子操作、并发数据安全。
func task08() {
	var counter int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				//原子操作自增值
				atomic.AddInt64(&counter, 1)
			}
		}()
	}
	wg.Wait()
	//以原子的方式读取值
	fmt.Printf("原子操作不带锁最终的值：%d\n", atomic.LoadInt64(&counter))
}

func main() {
	i := 1
	fmt.Println(task01(&i))

	slice := []int{1, 2, 3, 4, 5}
	fmt.Println(task02(&slice))
	task03()

	tasks := []Task{
		func() {
			fmt.Println("任务1：开始执行")
			time.Sleep(1 * time.Second)
			fmt.Println("任务1：执行结束")
		},
		func() {
			fmt.Println("任务2：开始执行")
			time.Sleep(2 * time.Second)
			fmt.Println("任务2：执行结束")
		},
		func() {
			fmt.Println("任务3：开始执行")
			time.Sleep(3 * time.Second)
			fmt.Println("任务3：执行结束")
		},
	}
	task04(tasks)

	rectangle := Rectangle{10, 10}
	circle := Circle{10}
	fmt.Printf("矩形的面积为：%.2f,周长为：%.2f\n", rectangle.Area(), rectangle.Perimeter())
	fmt.Printf("圆形的面积为：%.2f,周长为：%.2f\n", circle.Area(), circle.Perimeter())

	p := Person{
		Name: "Jack",
		Age:  30,
	}
	e := Employee{
		Person:     p,
		EmployeeID: 1,
	}
	e.PrintInfo()

	task05()
	task06()
	task07()
	task08()

}
