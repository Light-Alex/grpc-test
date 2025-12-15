// hello_server.go
package hello_controller

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "grpc-server-test/proto"
)

type HealthServer struct{}

// Check 实现健康检查
func (s *HealthServer) Check(ctx context.Context, req *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	log.Printf("Health check requested for service: %s", req.Service)

	// 这里可以添加自定义的健康检查逻辑
	// 例如：检查数据库连接、外部服务状态等

	return &grpc_health_v1.HealthCheckResponse{
		Status: grpc_health_v1.HealthCheckResponse_SERVING,
	}, nil
}

// Watch 实现健康监控接口（流式）
func (s *HealthServer) Watch(req *grpc_health_v1.HealthCheckRequest, stream grpc_health_v1.Health_WatchServer) error {
	// 发送初始状态
	initialResp, err := s.Check(stream.Context(), req)
	if err != nil {
		return err
	}

	if err := stream.Send(initialResp); err != nil {
		return err
	}

	// // 保持连接打开，直到客户端断开
	// <-stream.Context().Done()
	return nil
}

// List 实现服务列表接口（新添加的方法）
func (s *HealthServer) List(ctx context.Context, req *grpc_health_v1.HealthListRequest) (*grpc_health_v1.HealthListResponse, error) {
	log.Printf("Health list requested")

	// List 方法通常返回服务的整体健康状态
	// 或者可以返回特定服务的列表（根据实现需求）

	// 创建Statuses map，包含所有服务的健康状态
	statuses := make(map[string]*grpc_health_v1.HealthCheckResponse)

	// 添加hello.HelloService的健康状态
	statuses["hello.HelloService"] = &grpc_health_v1.HealthCheckResponse{
		Status: grpc_health_v1.HealthCheckResponse_SERVING,
	}

	return &grpc_health_v1.HealthListResponse{
		Statuses: statuses,
	}, nil
}

type HelloServer struct {
	pb.UnimplementedHelloServiceServer // 兼容性保障
}

// SayHello 实现简单 RPC
func (s *HelloServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	// 检查上下文是否已取消
	if ctx.Err() == context.Canceled {
		return nil, status.Error(codes.Canceled, "client cancelled the request")
	}

	// 读取元数据
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		log.Printf("Received metadata: %v", md)
	}

	// 创建和发送头部元数据
	header := metadata.Pairs("header-key", "header-value")
	grpc.SendHeader(ctx, header)

	// 创建和发送尾部元数据
	trailer := metadata.Pairs("trailer-key", "trailer-value")
	grpc.SetTrailer(ctx, trailer)

	// 验证请求参数
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name cannot be empty")
	}

	if req.Age < 0 {
		return nil, status.Errorf(codes.InvalidArgument, "age cannot be negative")
	}

	// 处理业务逻辑
	greeting := fmt.Sprintf("Hello, %s! (Age: %d)", req.Name, req.Age)

	// 返回响应
	return &pb.HelloResponse{
		Greeting:  greeting,
		Timestamp: timestamppb.Now(),
	}, nil
}

// LotsOfReplies 实现服务端流式 RPC
func (s *HelloServer) LotsOfReplies(req *pb.HelloRequest, stream pb.HelloService_LotsOfRepliesServer) error {
	// 模拟流式发送数据
	for i := 0; i < 5; i++ {
		// 检查流是否已关闭
		if stream.Context().Err() == context.Canceled {
			return status.Error(codes.Canceled, "client closed the stream")
		}

		response := &pb.HelloResponse{
			Greeting:  fmt.Sprintf("Reply #%d for %s", i+1, req.Name),
			Timestamp: timestamppb.Now(),
		}

		// 发送消息
		if err := stream.Send(response); err != nil {
			return err
		}

		// 模拟处理延迟
		time.Sleep(1 * time.Second)
	}

	return nil
}

// LotsOfGreetings 实现客户端流式 RPC
func (s *HelloServer) LotsOfGreetings(stream pb.HelloService_LotsOfGreetingsServer) error {
	var names []string
	for {
		// 接收客户端消息
		req, err := stream.Recv()
		if err == io.EOF {
			// 客户端结束发送
			return stream.SendAndClose(&pb.HelloResponse{
				Greeting:  fmt.Sprintf("Processed names: %v", names),
				Timestamp: timestamppb.Now(),
			})
		}
		if err != nil {
			return err
		}

		names = append(names, req.Name)
	}
}

// BidiHello 实现双向流式 RPC
func (s *HelloServer) BidiHello(stream pb.HelloService_BidiHelloServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		// 处理并返回响应
		resp := &pb.HelloResponse{
			Greeting:  fmt.Sprintf("Hello, %s!", req.Name),
			Timestamp: timestamppb.Now(),
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
}
