package feature_test

import (
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"

	grpcv1 "app/gen/grpclab/v1"
	"app/grpclab"
	"app/tests"
)

// テスト内容: CLI引数から接続先・名前・timeoutを受け取り、実際のgRPCサーバーの応答を標準出力へ書くことを確認する。
// 必要な理由: コマンドの入口から生成クライアント、RPC、出力までの配線ミスを利用者の実行方法に近い形で防ぐため。
func TestRunCLIRequestsGreeting(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("create test listener: %v", err)
	}

	server := grpc.NewServer()
	grpcv1.RegisterGreetingServiceServer(server, grpclab.NewGreetingServer())
	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.Serve(listener)
	}()
	t.Cleanup(func() {
		server.Stop()
		if err := <-serveErrors; err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("serve test gRPC server: %v", err)
		}
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("close test listener: %v", err)
		}
	})

	client := tests.New(t)
	client.Command("grpc:hello --target=" + listener.Addr().String() + " --name=Taro --timeout=1s").
		AssertSuccessful().AssertOutputContains("Hello, Taro!")
	client.Command("grpc:hello --timeout=invalid").AssertFailed()
	client.Command("grpc:hello --help").AssertSuccessful().AssertOutputContains("--target")
	client.Command("grpc:hello --target=127.0.0.1:1 --timeout=0s").AssertFailed()
}
