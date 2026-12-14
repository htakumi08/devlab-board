package commands

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	grpcv1 "app/gen/grpclab/v1"
)

type greetingClientFunc func(
	context.Context,
	*grpcv1.HelloRequest,
	...grpc.CallOption,
) (*grpcv1.HelloResponse, error)

func (f greetingClientFunc) Hello(
	ctx context.Context,
	request *grpcv1.HelloRequest,
	options ...grpc.CallOption,
) (*grpcv1.HelloResponse, error) {
	return f(ctx, request, options...)
}

// テスト内容: 指定した名前をHelloRequestへ設定し、HelloResponseのmessageを返すことを確認する。
// 必要な理由: CLI入力とprotobufのrequest/responseの対応が崩れる回帰を防ぐため。
func TestCallHelloReturnsGreeting(t *testing.T) {
	client := greetingClientFunc(func(
		_ context.Context,
		request *grpcv1.HelloRequest,
		_ ...grpc.CallOption,
	) (*grpcv1.HelloResponse, error) {
		if request.GetName() != "Taro" {
			t.Errorf("request name = %q; want %q", request.GetName(), "Taro")
		}

		return &grpcv1.HelloResponse{Message: "Hello, Taro!"}, nil
	})

	message, err := callHello(context.Background(), client, "Taro", time.Second)
	if err != nil {
		t.Fatalf("callHello() returned an error: %v", err)
	}
	if message != "Hello, Taro!" {
		t.Errorf("message = %q; want %q", message, "Hello, Taro!")
	}
}

// テスト内容: Hello RPCがエラーを返したとき、gRPCステータスコードを保ったまま呼び出し元へ返すことを確認する。
// 必要な理由: 接続障害などを成功として扱わず、上位処理がエラー種別を判定できる状態を守るため。
func TestCallHelloPreservesRPCError(t *testing.T) {
	client := greetingClientFunc(func(
		context.Context,
		*grpcv1.HelloRequest,
		...grpc.CallOption,
	) (*grpcv1.HelloResponse, error) {
		return nil, status.Error(codes.Unavailable, "server unavailable")
	})

	_, err := callHello(context.Background(), client, "Taro", time.Second)
	if err == nil {
		t.Fatal("callHello() returned nil error; want an RPC error")
	}
	if status.Code(err) != codes.Unavailable {
		t.Errorf("status code = %s; want %s", status.Code(err), codes.Unavailable)
	}
}

// テスト内容: RPCへ期限付きcontextを渡し、期限超過時にDeadlineExceededを返すことを確認する。
// 必要な理由: サーバーが応答しない場合にクライアントが無期限に停止する回帰を防ぐため。
func TestCallHelloAppliesTimeout(t *testing.T) {
	client := greetingClientFunc(func(
		ctx context.Context,
		_ *grpcv1.HelloRequest,
		_ ...grpc.CallOption,
	) (*grpcv1.HelloResponse, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})

	_, err := callHello(context.Background(), client, "Taro", 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v; want context deadline exceeded", err)
	}
}

func TestRequestGreetingPropagatesRPCError(t *testing.T) {
	_, err := requestGreeting(t.Context(), "127.0.0.1:1", "Taro", 0)
	if status.Code(err) != codes.DeadlineExceeded {
		t.Errorf("status code = %s; want %s", status.Code(err), codes.DeadlineExceeded)
	}
}
