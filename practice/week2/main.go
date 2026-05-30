package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	// 导入 gRPC 相关包
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	// 导入 gRPC Gateway 相关包
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	// 导入生成的 proto 包
	pb "practice/week2/proto"
)

// ========== gRPC 服务实现 ==========

// userService 实现了 UserServiceServer 接口
// 这个接口是在 proto 文件编译后自动生成的
// 必须实现所有在 proto 中定义的 RPC 方法
type userService struct {
	pb.UnimplementedUserServiceServer                    // 嵌入未实现的服务器，提供默认实现
	users                             map[int32]*pb.User // 模拟数据库存储用户
	nextID                            int32              // 下一个用户 ID
}

// NewUserService 创建新的用户服务实例
func NewUserService() *userService {
	// 初始化用户存储
	users := make(map[int32]*pb.User)

	// 添加一些测试数据
	users[1] = &pb.User{Id: 1, Name: "张三", Email: "zhangsan@example.com"}
	users[2] = &pb.User{Id: 2, Name: "李四", Email: "lisi@example.com"}

	return &userService{
		users:  users,
		nextID: 3, // 下一个新用户的 ID 从 3 开始
	}
}

// CreateUser 实现创建用户的 RPC 方法
// ctx 是上下文，用于控制请求的生命周期
// req 是请求消息，包含客户端发送的数据
func (s *userService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	// 创建新用户
	user := &pb.User{
		Id:    s.nextID,  // 分配新的 ID
		Name:  req.Name,  // 从请求中获取用户名
		Email: req.Email, // 从请求中获取邮箱
	}

	// 存储用户
	s.users[s.nextID] = user
	s.nextID++ // ID 自增

	// 记录日志
	log.Printf("创建用户：ID=%d, Name=%s, Email=%s\n", user.Id, user.Name, user.Email)

	// 返回创建的用户
	return user, nil
}

// GetUser 实现获取用户的 RPC 方法
func (s *userService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	// 从存储中查找用户
	user, ok := s.users[req.Id]
	if !ok {
		// 用户不存在，返回错误
		// return nil, fmt.Errorf("用户不存在：ID=%d", req.Id) // 使用 fmt.Errorf 返回gRPC的 Unknown 错误， gRPC 状态码 2
		return nil, status.Error(codes.NotFound, "用户不存在") // 使用 status.Error 返回标准 gRPC 错误， gRPC 状态码 5
	}

	// 记录日志
	log.Printf("获取用户：ID=%d, Name=%s\n", user.Id, user.Name)

	// 返回找到的用户
	return user, nil
}

// ========== 主函数 ==========

func main() {
	fmt.Println("========================================")
	fmt.Println("   Go 语言学习与实践 - 第 2 周")
	fmt.Println("   gRPC 与 Gateway 实践")
	fmt.Println("========================================\n")

	// 创建用户服务
	userService := NewUserService()

	// ========== 启动 gRPC 服务器 ==========
	log.Println("启动 gRPC 服务器...")

	// 创建 gRPC 服务器实例
	grpcServer := grpc.NewServer()

	// 注册用户服务到 gRPC 服务器
	// pb.RegisterUserServiceServer 是自动生成的注册函数
	pb.RegisterUserServiceServer(grpcServer, userService)

	// 启用 gRPC 反射服务
	// 反射服务允许客户端动态查询服务信息
	// grpcurl 等工具需要这个功能
	reflection.Register(grpcServer)

	// 创建监听器，监听 9090 端口
	// "localhost:9090" 表示只监听本地
	listener, err := net.Listen("tcp", "localhost:9090")
	if err != nil {
		log.Fatalf("gRPC 服务器监听失败：%v", err)
	}

	// 在 goroutine 中启动 gRPC 服务器
	// 使用 goroutine 让 gRPC 和 Gateway 并行运行
	go func() {
		log.Println("gRPC 服务器监听在 :9090")
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("gRPC 服务器运行失败：%v", err)
		}
	}()

	// ========== 启动 gRPC Gateway ==========
	log.Println("启动 gRPC Gateway...")

	// 创建 Gateway 的 HTTP 多路复用器
	// runtime.NewRuntime 创建一个新的 HTTP 运行时
	mux := runtime.NewServeMux()

	// 注册 Gateway 到 gRPC 服务器
	// 这会将 HTTP 请求转换为 gRPC 请求
	// dialOptions 配置连接选项
	ctx := context.Background()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	// 将 Gateway 连接到 gRPC 服务器
	// "localhost:9090" 是 gRPC 服务器的地址
	if err := pb.RegisterUserServiceHandlerFromEndpoint(ctx, mux, "localhost:9090", opts); err != nil {
		log.Fatalf("Gateway 注册失败：%v", err)
	}

	// 创建 HTTP 服务器
	// Gateway 本质上是一个 HTTP 服务器
	gatewayServer := &http.Server{
		Addr:         ":8080",         // 监听 8080 端口
		Handler:      mux,             // 使用 Gateway 的多路复用器
		ReadTimeout:  5 * time.Second, // 读取超时 5 秒
		WriteTimeout: 5 * time.Second, // 写入超时 5 秒
	}

	// 打印访问信息
	fmt.Println("========================================")
	fmt.Println("服务已启动！")
	fmt.Println("========================================")
	fmt.Println("gRPC 服务地址：grpc://localhost:9090")
	fmt.Println("Gateway 服务地址：http://localhost:8080")
	fmt.Println("\n可用的 API：")
	fmt.Println("  POST   http://localhost:8080/v1/users")
	fmt.Println("         请求体：{\"name\":\"用户名\",\"email\":\"邮箱\"}")
	fmt.Println("  GET    http://localhost:8080/v1/users/{id}")
	fmt.Println("\n测试命令：")
	fmt.Println("  # 创建用户")
	fmt.Println("  curl -X POST http://localhost:8080/v1/users \\")
	fmt.Println("    -H 'Content-Type: application/json' \\")
	fmt.Println("    -d '{\"name\":\"王五\",\"email\":\"wangwu@example.com\"}'")
	fmt.Println("\n  # 获取用户")
	fmt.Println("  curl http://localhost:8080/v1/users/1")
	fmt.Println("\n按 Ctrl+C 停止服务器")
	fmt.Println("========================================\n")

	// 启动 Gateway 服务器
	// 这是主线程，会阻塞直到服务器停止
	if err := gatewayServer.ListenAndServe(); err != nil {
		log.Fatalf("Gateway 服务器运行失败：%v", err)
	}
}
