package grpcx

import (
	"context"
	"os"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// MetadataService carries the caller service name only in the local insecure
// development fallback. In shared environments the mTLS client certificate is
// authoritative and this header is ignored.
const MetadataService = "x-littlecafe-service"

// ServiceNameFromContext resolves the authenticated caller service. A verified
// mTLS client certificate wins; otherwise development may use the metadata
// fallback when mTLS is explicitly disabled.
func ServiceNameFromContext(ctx context.Context) (string, error) {
	if p, ok := peer.FromContext(ctx); ok && p.AuthInfo != nil {
		if tlsInfo, ok := p.AuthInfo.(credentials.TLSInfo); ok {
			for _, chain := range tlsInfo.State.VerifiedChains {
				if len(chain) > 0 {
					return normalizeServiceName(chain[0].Subject.CommonName), nil
				}
			}
		}
	}
	if os.Getenv("SERVER_ENV") == "development" && os.Getenv("GRPC_MTLS_REQUIRED") != "true" {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if values := md.Get(MetadataService); len(values) > 0 {
				if name := normalizeServiceName(values[0]); name != "" {
					return name, nil
				}
			}
		}
	}
	return "", status.Error(codes.PermissionDenied, "service identity is required")
}

// RequireService rejects callers that are not in the allowed service set.
func RequireService(ctx context.Context, allowed ...string) error {
	name, err := ServiceNameFromContext(ctx)
	if err != nil {
		return err
	}
	for _, candidate := range allowed {
		if name == candidate {
			return nil
		}
	}
	return status.Errorf(codes.PermissionDenied, "service %q is not allowed to call this RPC", name)
}

// ContextWithServiceName adds the local-development service header.
func ContextWithServiceName(ctx context.Context, service string) context.Context {
	if strings.TrimSpace(service) == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, MetadataService, service)
}

func normalizeServiceName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, "-client")
	name = strings.TrimSuffix(name, ".littlecafe.internal")
	return name
}

func serviceNameUnaryClientInterceptor(service string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		return invoker(ContextWithServiceName(ctx, service), method, req, reply, cc, opts...)
	}
}

func serviceNameStreamClientInterceptor(service string) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		return streamer(ContextWithServiceName(ctx, service), desc, cc, method, opts...)
	}
}
