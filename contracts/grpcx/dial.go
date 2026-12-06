package grpcx

import (
	"fmt"
	"net/url"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// DialService opens an mTLS-authenticated connection. Plaintext is not
// accepted; local development uses certificates from .secrets/certs.
func DialService(rawURL string, files MTLSFiles) (*grpc.ClientConn, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("grpcx: service URL is required")
	}
	target := rawURL
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
		target = parsed.Host
	}
	creds, err := ClientTransportCredentials(files)
	if err != nil {
		return nil, err
	}
	return grpc.NewClient(target,
		grpc.WithTransportCredentials(creds),
		grpc.WithChainUnaryInterceptor(LocaleUnaryClientInterceptor()),
		grpc.WithChainStreamInterceptor(LocaleStreamClientInterceptor()),
	)
}

// DialServiceInsecure opens a plaintext connection for local development only.
// The caller service name is sent as metadata and is accepted by the server only
// when SERVER_ENV=development and GRPC_MTLS_REQUIRED is not true.
func DialServiceInsecure(rawURL string, serviceName string) (*grpc.ClientConn, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("grpcx: service URL is required")
	}
	target := rawURL
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
		target = parsed.Host
	}
	return grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(LocaleUnaryClientInterceptor(), serviceNameUnaryClientInterceptor(serviceName)),
		grpc.WithChainStreamInterceptor(LocaleStreamClientInterceptor(), serviceNameStreamClientInterceptor(serviceName)),
	)
}
