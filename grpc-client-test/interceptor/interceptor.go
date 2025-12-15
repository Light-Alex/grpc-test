package interceptor

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// 一元拦截器
/* 完整执行顺序
1. client.SayHello(ctx, req) 被调用
2. 进入 unaryClientInterceptor 前置处理（开始计时）
3. invoker(ctx, method, req, reply, cc, opts...) 执行：
   - 发送请求到服务端
   - 等待服务端处理
   - 接收服务端响应
   - 将响应数据填充到 reply 参数中
4. 回到拦截器的后置处理：
   - 计算执行时间
   - 打印 "Invoked RPC method=xxx; Duration=xxx; Error=xxx"
5. 返回到 callSayHello 函数
6. 打印 "SayHello response: xxx"
*/
func UnaryClientInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	// 前置处理
	start := time.Now()

	// 调用方法
	err := invoker(ctx, method, req, reply, cc, opts...)

	// 后置处理
	log.Printf("Invoked RPC method=%s; Duration=%s; Error=%v", method, time.Since(start), err)

	return err
}

// 流拦截器
func StreamClientInterceptor(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	// 前置处理
	log.Printf("Starting stream for method: %s", method)

	// 创建流
	stream, err := streamer(ctx, desc, cc, method, opts...)
	if err != nil {
		return nil, err
	}

	// 包装流
	return &wrappedClientStream{stream}, nil
}

type wrappedClientStream struct {
	grpc.ClientStream
}

func (w *wrappedClientStream) RecvMsg(m interface{}) error {
	err := w.ClientStream.RecvMsg(m)
	if err != nil {
		log.Printf("Receive message error: %v", err)
		return err
	}
	log.Printf("Client received message: %v", m)
	return nil
}

func (w *wrappedClientStream) SendMsg(m interface{}) error {
	log.Printf("Client sending message: %v", m)
	return w.ClientStream.SendMsg(m)
}
