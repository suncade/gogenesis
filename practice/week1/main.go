package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// ========== 练习1：基本语法 ==========
// Go 的基本语法：变量、函数、结构体

// Person 结构体：演示结构体的定义和使用
// 结构体是 Go 中自定义数据类型的基本方式
type Person struct {
	Name string // 姓名
	Age  int    // 年龄
}

// Greet 函数：演示函数的定义和返回值
// Go 的函数可以有多个返回值，这是 Go 的特色之一
func Greet(name string) string {
	// fmt.Sprintf 用于格式化字符串，类似于 C 的 printf
	return "你好，" + name + "！"
}

// Add 函数：演示多个返回值
// 返回两个值：结果和错误
func Add(a, b int) (int, error) {
	// 模拟一个可能的错误情况
	if a < 0 || b < 0 {
		// 返回错误：错误是 Go 中处理异常的标准方式
		return 0, fmt.Errorf("负数相加可能有问题")
	}
	// 返回结果和 nil（表示没有错误）
	return a + b, nil
}

// PointerDemo 函数：演示指针和解引用
// 指针存储变量的内存地址，通过指针可以修改原始变量的值
func PointerDemo() {
	fmt.Println("\n--- 指针和解引用 ---")

	// 声明一个变量
	num := 10
	fmt.Printf("原始值：%d，地址：%p\n", num, &num)

	// 声明一个指针变量，存储 num 的地址
	// & 操作符获取变量的地址
	var ptr *int = &num
	fmt.Printf("指针值（地址）：%p，指针指向的值：%d\n", ptr, *ptr)

	// 通过指针修改原始变量的值
	// * 操作符解引用指针，访问指针指向的值
	*ptr = 20
	fmt.Printf("通过指针修改后，num 的值：%d\n", num)

	// 指针的默认值是 nil
	var nilPtr *int
	fmt.Printf("未初始化的指针：%v\n", nilPtr)
}

// ArraySliceDemo 函数：演示数组和切片的长度与容量
func ArraySliceDemo() {
	fmt.Println("\n--- 数组和切片的长度与容量 ---")

	// 数组：固定长度，长度是类型的一部分
	// [3]int 表示长度为 3 的整型数组
	arr := [3]int{1, 2, 3}
	fmt.Printf("数组：%v，长度：%d\n", arr, len(arr))

	// 切片：动态长度，是对数组的引用
	// 切片的长度：切片中实际元素的个数
	// 切片的容量：从切片第一个元素到底层数组最后一个元素的个数
	slice := []int{1, 2, 3, 4, 5}
	fmt.Printf("切片：%v，长度：%d，容量：%d\n", slice, len(slice), cap(slice))

	// 使用 make 创建切片，可以指定长度和容量
	// make([]int, 3, 5) 创建长度为 3、容量为 5 的切片
	slice2 := make([]int, 3, 5)
	fmt.Printf("make 创建的切片：%v，长度：%d，容量：%d\n", slice2, len(slice2), cap(slice2))

	// append 向切片追加元素
	// 如果追加后超过容量，容量会自动扩容（通常是翻倍）
	slice2 = append(slice2, 4, 5)
	fmt.Printf("append 后的切片：%v，长度：%d，容量：%d\n", slice2, len(slice2), cap(slice2))

	// 切片的切片操作
	// slice[1:4] 表示从索引 1 到 4（不包含 4）的元素
	subSlice := slice[1:4]
	fmt.Printf("子切片 slice[1:4]：%v，长度：%d，容量：%d\n", subSlice, len(subSlice), cap(subSlice))
	fmt.Printf("注意：子切片的容量是从子切片起始位置到底层数组末尾：%d\n", cap(subSlice))
}

// ========== 练习2：简单的命令行工具（Todo List）==========
// 练习演示如何实现一个简单的命令行工具

// Todo 结构体：表示一个待办事项
type Todo struct {
	ID          int    // ID：唯一标识
	Title       string // 标题：待办事项的内容
	Completed   bool   // 完成状态：是否已完成
	CreatedTime string // 创建时间
}

// TodoList 类型：存储所有的待办事项
// 使用切片来存储多个 Todo
type TodoList []Todo

// Add 方法：添加新的待办事项
// (t *TodoList) 是接收者，表示这个方法属于 TodoList 类型
// 使用指针接收者可以修改原始数据
func (t *TodoList) Add(title string) {
	// 获取当前时间并格式化为字符串
	timeStr := time.Now().Format("2006-01-02 15:04:05")

	// 创建新的待办事项
	newTodo := Todo{
		ID:          len(*t) + 1, // ID 使用切片长度+1
		Title:       title,
		Completed:   false,
		CreatedTime: timeStr,
	}

	// 将新的待办事项追加到切片中
	*t = append(*t, newTodo)

	fmt.Printf("✓ 已添加：%s\n", title)
}

// List 方法：列出所有待办事项
// 这里使用值接收者，因为我们只需要读取数据
func (t TodoList) List() {
	fmt.Println("\n=== 待办事项列表 ===")

	// 遍历切片中的每个待办事项
	// range 关键字用于遍历切片、映射等集合
	for _, todo := range t {
		// 根据完成状态显示不同的符号
		status := "□" // 未完成
		if todo.Completed {
			status = "✓" // 已完成
		}

		// 打印待办事项
		fmt.Printf("%s [%d] %s (%s)\n", status, todo.ID, todo.Title, todo.CreatedTime)
	}
	fmt.Println("==================\n")
}

// Complete 方法：标记待办事项为已完成
func (t *TodoList) Complete(id int) {
	// 遍历查找指定 ID 的待办事项
	for i := range *t {
		if (*t)[i].ID == id {
			(*t)[i].Completed = true
			fmt.Printf("✓ 已完成：%s\n", (*t)[i].Title)
			return
		}
	}
	fmt.Printf("✗ 未找到 ID 为 %d 的待办事项\n", id)
}

// ========== 练习3：goroutine 和 channel ==========
// 练习演示 Go 的并发编程：goroutine 和 channel

// GoroutineDemo 函数：演示 goroutine 的基本使用
// goroutine 是 Go 的轻量级线程，通过 go 关键字启动
func GoroutineDemo() {
	fmt.Println("\n--- goroutine 基础 ---")

	// 普通函数调用：顺序执行
	fmt.Println("主函数开始")

	// 启动一个 goroutine
	// go 关键字让函数在新线程中并发执行
	go func() {
		fmt.Println("  goroutine 1：我在并发执行")
	}()

	// 启动另一个 goroutine
	go func(msg string) {
		fmt.Println("  goroutine 2：" + msg)
	}("你好，并发！")

	// 让主函数稍微等待，让 goroutine 有时间执行
	// 注意：实际开发用 channel 或 sync.WaitGroup
	time.Sleep(100 * time.Millisecond)

	fmt.Println("主函数结束")
}

// ChannelDemo 函数：演示 channel 的基本使用
// channel 用于 goroutine 之间通信和同步
func ChannelDemo() {
	fmt.Println("\n--- channel 基础 ---")

	// 创建一个 channel
	// make(chan int) 创建一个整型 channel
	ch := make(chan int)

	// 启动一个 goroutine 发送数据
	go func() {
		fmt.Println("  发送方：准备发送数据...")
		ch <- 42 // 发送数据到 channel
		fmt.Println("  发送方：数据已发送")
	}()

	// 主 goroutine 接收数据
	// <-ch 从 channel 接收数据，会阻塞直到有数据可读
	fmt.Println("接收方：等待数据...")
	value := <-ch
	fmt.Printf("接收方：收到数据：%d\n", value)

	// 演示带缓冲的 channel
	// make(chan int, 2) 创建容量为 2 的缓冲 channel
	bufferedCh := make(chan int, 2)
	bufferedCh <- 1 // 发送数据，不会阻塞（因为还有空间）
	bufferedCh <- 2 // 发送数据，不会阻塞
	fmt.Printf("带缓冲 channel：已发送 2 个数据，容量：%d\n", cap(bufferedCh))

	// 接收数据
	fmt.Printf("接收：%d\n", <-bufferedCh)
	fmt.Printf("接收：%d\n", <-bufferedCh)
}

// WorkerPoolDemo 函数：演示简单的 worker pool 模式
// 这是并发编程中常用的模式
func WorkerPoolDemo() {
	fmt.Println("\n--- worker pool 模式 ---")

	// 创建任务 channel 和结果 channel
	tasks := make(chan int, 5)
	results := make(chan int, 5)

	// 启动 3 个 worker goroutine
	// worker 会从 tasks channel 接收任务，处理完后发送到 results channel
	for i := 1; i <= 3; i++ {
		go worker(i, tasks, results)
	}

	// 发送 5 个任务
	for j := 1; j <= 5; j++ {
		fmt.Printf("发送任务：%d\n", j)
		tasks <- j
	}
	close(tasks) // 关闭 tasks channel，告诉 worker 没有更多任务了

	// 接收 5 个结果
	for k := 1; k <= 5; k++ {
		result := <-results
		fmt.Printf("收到结果：%d\n", result)
	}
}

// worker 函数：处理任务的 worker
func worker(id int, tasks <-chan int, results chan<- int) {
	for task := range tasks {
		// 模拟任务处理
		time.Sleep(50 * time.Millisecond)
		fmt.Printf("  worker %d 处理任务：%d\n", id, task)
		results <- task * 2 // 发送结果
	}
}

// ========== 练习4：简单的 HTTP 服务器 ==========
// 练习演示如何创建一个简单的 HTTP 服务器

// Response 结构体：统一的服务器响应格式
type Response struct {
	Code    int         `json:"code"`    // 状态码：json tag 指定 JSON 字段名
	Message string      `json:"message"` // 消息
	Data    interface{} `json:"data"`    // 数据：interface{} 可以是任意类型
}

// User 结构体：演示如何返回结构化数据
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// sendJSON 辅助函数：发送 JSON 响应
// http.ResponseWriter 用于写入 HTTP 响应
// http.Request 包含客户端的请求信息
func sendJSON(w http.ResponseWriter, code int, message string, data interface{}) {
	// 设置响应头：告诉客户端返回的是 JSON
	w.Header().Set("Content-Type", "application/json")

	// 设置 HTTP 状态码
	w.WriteHeader(code)

	// 创建响应对象
	response := Response{
		Code:    code,
		Message: message,
		Data:    data,
	}

	// 将响应对象编码为 JSON 并发送
	// json.NewEncoder 创建一个 JSON 编码器
	// Encode 方法将对象编码为 JSON 并写入响应
	json.NewEncoder(w).Encode(response)
}

// helloHandler 处理函数：处理 /hello 路径的请求
// http.HandlerFunc 是一个函数类型，用于处理 HTTP 请求
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// 只处理 GET 请求
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, "只支持 GET 请求", nil)
		return
	}

	// 获取 URL 参数中的 name
	// r.URL.Query() 获取查询参数
	// Get 方法获取指定名称的参数值
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "访客"
	}

	// 返回成功响应
	sendJSON(w, http.StatusOK, "成功", map[string]string{
		"message": "你好，" + name + "！",
	})
}

// usersHandler 处理函数：处理 /users 路径的请求
func usersHandler(w http.ResponseWriter, r *http.Request) {
	// 模拟用户数据
	users := []User{
		{ID: 1, Name: "张三", Email: "zhangsan@example.com"},
		{ID: 2, Name: "李四", Email: "lisi@example.com"},
		{ID: 3, Name: "王五", Email: "wangwu@example.com"},
	}

	// 返回用户列表
	sendJSON(w, http.StatusOK, "成功", users)
}

// ========== 主函数 ==========
func main() {
	fmt.Println("========================================")
	fmt.Println("   Go 语言学习与实践 - 第 1 周")
	fmt.Println("========================================\n")

	// ========== 运行练习1：基本语法 ==========
	fmt.Println("--- 练习1：基本语法 ---")

	// 变量声明和初始化
	// := 是短变量声明，自动推断类型
	name := "小明"
	age := 25
	fmt.Printf("姓名：%s，年龄：%d\n", name, age)

	// 调用 Greet 函数
	greeting := Greet(name)
	fmt.Println(greeting)

	// 调用 Add 函数，处理多个返回值
	result, err := Add(10, 20)
	if err != nil {
		// 有错误时打印错误
		fmt.Println("错误：", err)
	} else {
		fmt.Printf("10 + 20 = %d\n", result)
	}

	// 使用结构体
	person := Person{Name: "小红", Age: 23}
	fmt.Printf("结构体：%+v\n", person)

	// 演示指针和解引用
	PointerDemo()

	// 演示数组和切片的长度与容量
	ArraySliceDemo()

	fmt.Println("\n--- 练习1 完成 ---\n")

	// ========== 运行练习2：Todo List ==========
	fmt.Println("--- 练习2：Todo List 命令行工具 ---")

	// 创建待办事项列表
	var todos TodoList

	// 添加几个待办事项
	todos.Add("学习 Go 语言")
	todos.Add("完成作业")
	todos.Add("复习基础知识")

	// 列出所有待办事项
	todos.List()

	// 标记第一个待办事项为已完成
	todos.Complete(1)

	// 再次列出，可以看到第一个已完成
	todos.List()

	fmt.Println("--- 练习2 完成 ---\n")

	// ========== 运行练习3：goroutine 和 channel ==========
	fmt.Println("--- 练习3：goroutine 和 channel ---")

	// 演示 goroutine 基础
	GoroutineDemo()

	// 演示 channel 基础
	ChannelDemo()

	// 演示 worker pool 模式
	WorkerPoolDemo()

	fmt.Println("--- 练习3 完成 ---\n")

	// ========== 运行练习4：HTTP 服务器 ==========
	fmt.Println("--- 练习4：HTTP 服务器 ---")
	fmt.Println("服务器启动中...")
	fmt.Println("访问地址：")
	fmt.Println("  http://localhost:8080/hello?name=你的名字")
	fmt.Println("  http://localhost:8080/users")
	fmt.Println("按 Ctrl+C 停止服务器\n")

	// 注册路由处理函数
	// http.HandleFunc 将 URL 路径和处理函数关联起来
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/users", usersHandler)

	// 启动 HTTP 服务器
	// http.ListenAndServe 在指定端口监听请求
	// ":8080" 表示监听所有网络接口的 8080 端口
	// 如果启动失败，log.Fatal 会打印错误并退出程序
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("服务器启动失败：", err)
	}
}
