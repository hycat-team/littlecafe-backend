package grpcx

import (
	"context"
	"testing"

	"google.golang.org/grpc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestRequireServiceUsesDevelopmentMetadata(t *testing.T) {
	t.Setenv("SERVER_ENV", "development")
	t.Setenv("GRPC_MTLS_REQUIRED", "false")
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataService, "platform-client"))
	if err := RequireService(ctx, "platform"); err != nil {
		t.Fatalf("RequireService(platform): %v", err)
	}
	err := RequireService(ctx, "experience")
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("RequireService(experience) = %v, want PermissionDenied", err)
	}
}

func TestRequireServiceRejectsMissingIdentity(t *testing.T) {
	t.Setenv("SERVER_ENV", "production")
	t.Setenv("GRPC_MTLS_REQUIRED", "true")
	if err := RequireService(context.Background(), "platform"); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("RequireService = %v, want PermissionDenied", err)
	}
}

func TestNormalizeServiceName(t *testing.T) {
	for input, want := range map[string]string{
		"platform-client":                     "platform",
		"platform-client.littlecafe.internal": "platform-client",
		"commerce":                            "commerce",
		"":                                    "",
	} {
		if got := normalizeServiceName(input); got != want {
			t.Fatalf("normalizeServiceName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestContextWithServiceNameAndInterceptors(t *testing.T) {
	ctx := ContextWithServiceName(context.Background(), "platform")
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok || len(md.Get(MetadataService)) != 1 || md.Get(MetadataService)[0] != "platform" {
		t.Fatalf("outgoing metadata = %v", md)
	}
	if got := ContextWithServiceName(context.Background(), "  "); got == nil {
		t.Fatal("empty service name must return the original context")
	}

	interceptor := serviceNameUnaryClientInterceptor("platform")
	invoker := func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok || md.Get(MetadataService)[0] != "platform" {
			t.Fatalf("unary interceptor metadata = %v", md)
		}
		return nil
	}
	if err := interceptor(context.Background(), "/test.Service/Call", nil, nil, nil, invoker); err != nil {
		t.Fatalf("unary interceptor: %v", err)
	}

	streamInterceptor := serviceNameStreamClientInterceptor("platform")
	streamer := func(ctx context.Context, _ *grpc.StreamDesc, _ *grpc.ClientConn, _ string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok || md.Get(MetadataService)[0] != "platform" {
			t.Fatalf("stream interceptor metadata = %v", md)
		}
		return nil, nil
	}
	if _, err := streamInterceptor(context.Background(), &grpc.StreamDesc{}, nil, "/test.Service/Stream", streamer); err != nil {
		t.Fatalf("stream interceptor: %v", err)
	}
}
