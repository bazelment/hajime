package greeterservice

import (
	"context"
	"log/slog"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/bazelment/hajime/grpc_example/proto/greeter"
)

func TestSayHello(t *testing.T) {
	t.Parallel()
	svc := newTestService()

	resp, err := svc.SayHello(context.Background(), &pb.HelloRequest{Name: "World"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message != "Hello World!" {
		t.Errorf("got %q, want %q", resp.Message, "Hello World!")
	}
}

func TestSayHello_EmptyName(t *testing.T) {
	t.Parallel()
	svc := newTestService()

	_, err := svc.SayHello(context.Background(), &pb.HelloRequest{Name: ""})
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	st := status.Convert(err)
	if st.Code() != codes.InvalidArgument {
		t.Errorf("got code %v, want %v", st.Code(), codes.InvalidArgument)
	}
}

func newTestService() *Service {
	logger := slog.Default()
	client := openfeature.NewClient("test")
	return New(logger, client, nil)
}
