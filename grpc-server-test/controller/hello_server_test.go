// hello_server_test.go
package hello_controller

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "grpc-server-test/proto"
)

func TestSayHello(t *testing.T) {
	s := &HelloServer{}

	tests := []struct {
		name    string
		req     *pb.HelloRequest
		wantErr bool
		code    codes.Code
	}{
		{
			name:    "valid request",
			req:     &pb.HelloRequest{Name: "Test", Age: 30},
			wantErr: false,
		},
		{
			name:    "empty name",
			req:     &pb.HelloRequest{Name: "", Age: 30},
			wantErr: true,
			code:    codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := s.SayHello(context.Background(), tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("SayHello() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				st, ok := status.FromError(err)
				if !ok || st.Code() != tt.code {
					t.Errorf("Expected code %v, got %v", tt.code, st.Code())
				}
				return
			}

			if res.Greeting == "" {
				t.Error("Expected non-empty greeting")
			}
		})
	}
}
