# 第 1 周实践练习

## 练习内容
练习包含 4 个部分，涵盖了 Go 语言的基础语法：

1. **基本语法练习**
   - 变量、常量、函数
   - 结构体和方法
   - 多返回值和错误处理
   - 指针和解引用
   - 数组和切片的长度与容量

2. **Todo List 命令行工具**
   - 结构体的使用
   - 切片操作
   - 方法定义

3. **goroutine 和 channel**
   - goroutine 的基本使用
   - channel 的发送和接收
   - worker pool 模式

4. **HTTP 服务器**
   - HTTP 请求处理
   - JSON 数据序列化
   - 路由注册

## 运行方式

### 1. 进入目录
```bash
cd practice/week1
```

### 2. 运行程序
```bash
go run main.go
```

### 3. 访问 HTTP 服务
程序启动后，可以访问以下地址：

- 问候接口：
  ```
  http://localhost:8080/hello?name=你的名字
  ```

- 用户列表接口：
  ```
  http://localhost:8080/users
  ```

### 4. 停止服务器
按 `Ctrl + C` 停止服务器

## 代码说明

### 练习1：基本语法
- `Person` 结构体：演示结构体定义
- `Greet()` 函数：演示函数定义和返回值
- `Add()` 函数：演示多返回值和错误处理
- `PointerDemo()` 函数：演示指针和解引用
- `ArraySliceDemo()` 函数：演示数组和切片的长度与容量

### 练习2：Todo List
- `Todo` 结构体：待办事项的数据结构
- `TodoList` 类型：存储所有待办事项
- `Add()` 方法：添加新的待办事项
- `List()` 方法：列出所有待办事项
- `Complete()` 方法：标记待办事项为已完成

### 练习3：goroutine 和 channel
- `GoroutineDemo()` 函数：演示 goroutine 的基本使用
- `ChannelDemo()` 函数：演示 channel 的发送和接收
- `WorkerPoolDemo()` 函数：演示 worker pool 模式
- `worker()` 函数：处理任务的 worker

### 练习4：HTTP 服务器
- `Response` 结构体：统一的响应格式
- `User` 结构体：用户数据模型
- `sendJSON()` 辅助函数：发送 JSON 响应
- `helloHandler()` 处理函数：处理问候请求
- `usersHandler()` 处理函数：处理用户列表请求

## 学习要点

1. **变量声明**
   - `var name string` - 标准声明
   - `name := "小明"` - 短声明（自动推断类型）

2. **结构体**
   - 定义：`type Person struct { ... }`
   - 初始化：`person := Person{Name: "小红", Age: 23}`

3. **指针**
   - 取地址：`ptr := &num`
   - 解引用：`value := *ptr`

4. **数组与切片**
   - 数组：固定长度 `[3]int`
   - 切片：动态长度 `[]int`
   - 长度：`len(slice)`
   - 容量：`cap(slice)`

5. **函数**
   - 单返回值：`func Add(a, b int) int`
   - 多返回值：`func Add(a, b int) (int, error)`

6. **方法**
   - 值接收者：`func (t TodoList) List()`
   - 指针接收者：`func (t *TodoList) Add(title string)`

7. **错误处理**
   - 返回错误：`return 0, fmt.Errorf("错误信息")`
   - 检查错误：`if err != nil { ... }`

8. **goroutine**
   - 启动：`go func() { ... }()`
   - 轻量级线程，并发执行

9. **channel**
   - 创建：`ch := make(chan int)`
   - 发送：`ch <- value`
   - 接收：`value := <-ch`
   - 带缓冲：`ch := make(chan int, 2)`

10. **HTTP 服务器**
    - 注册路由：`http.HandleFunc("/path", handler)`
    - 启动服务：`http.ListenAndServe(":8080", nil)`